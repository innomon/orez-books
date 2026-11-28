package mirrordrive

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"

	"go-pear/pkg/hyperdrive"
	"go-pear/pkg/localdrive"
)

// Drive represents any filesystem interface capable of participating in mirroring.
type Drive interface {
	Get(path string) ([]byte, *hyperdrive.Entry, error)
	PutWithOpts(path string, content []byte, opts *hyperdrive.FileOptions) (*hyperdrive.Entry, error)
	Stat(path string) (*hyperdrive.Entry, error)
	Del(path string) error
	List(prefix string) ([]*hyperdrive.Entry, error)
	CreateReadStream(path string) (io.ReadCloser, *hyperdrive.Entry, error)
	Symlink(linkPath string, targetPath string) (*hyperdrive.Entry, error)
}

// WatchableDrive represents a Drive that can emit change notifications.
type WatchableDrive interface {
	Drive
	Watch() <-chan localdrive.WatchEvent
}

// Action represents a planned mirror action.
type Action string

const (
	ActionAdd    Action = "add"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
	ActionSkip   Action = "skip"
)

// PlanItem represents a single file difference to be applied.
type PlanItem struct {
	Action   Action
	Path     string
	SrcEntry *hyperdrive.Entry
	DstEntry *hyperdrive.Entry
}

// Options configures drive mirror execution.
type Options struct {
	Prefix      string
	Prune       bool
	DryRun      bool
	Concurrency int
	Filter      func(path string) bool
	OnAdd       func(entry *hyperdrive.Entry)
	OnUpdate    func(entry *hyperdrive.Entry)
	OnDelete    func(path string)
	OnSkip      func(path string)
	OnError     func(path string, err error)
}

// Stats records metrics of a mirror operation.
type Stats struct {
	Added   int    `json:"added"`
	Updated int    `json:"updated"`
	Deleted int    `json:"deleted"`
	Skipped int    `json:"skipped"`
	Bytes   uint64 `json:"bytes"`
}

// Mirror executes a differential synchronization from src to dst.
func Mirror(ctx context.Context, src Drive, dst Drive, opts *Options) (*Stats, error) {
	if opts == nil {
		opts = &Options{}
	}

	plan, stats, err := Diff(ctx, src, dst, opts)
	if err != nil {
		return nil, fmt.Errorf("mirror diff failed: %w", err)
	}

	if opts.DryRun {
		return stats, nil
	}

	workers := opts.Concurrency
	if workers <= 0 {
		workers = 1
	}
	pool := NewConcurrentPool(workers)
	var cbMu sync.Mutex

	for _, item := range plan {
		select {
		case <-ctx.Done():
			pool.Close()
			return stats, ctx.Err()
		default:
		}

		itemCopy := item
		pool.Submit(func() {
			select {
			case <-ctx.Done():
				return
			default:
			}

			switch itemCopy.Action {
			case ActionAdd, ActionUpdate:
				if itemCopy.SrcEntry != nil && itemCopy.SrcEntry.LinkName != "" {
					if _, err := dst.Symlink(itemCopy.Path, itemCopy.SrcEntry.LinkName); err != nil {
						cbMu.Lock()
						if opts.OnError != nil {
							opts.OnError(itemCopy.Path, err)
						}
						cbMu.Unlock()
						return
					}
					cbMu.Lock()
					if itemCopy.Action == ActionAdd && opts.OnAdd != nil {
						opts.OnAdd(itemCopy.SrcEntry)
					} else if itemCopy.Action == ActionUpdate && opts.OnUpdate != nil {
						opts.OnUpdate(itemCopy.SrcEntry)
					}
					cbMu.Unlock()
					return
				}

				data, entry, err := src.Get(itemCopy.Path)
				if err != nil {
					cbMu.Lock()
					if opts.OnError != nil {
						opts.OnError(itemCopy.Path, err)
					}
					cbMu.Unlock()
					return
				}

				fileOpts := &hyperdrive.FileOptions{
					Executable: entry.Executable,
					Metadata:   entry.Metadata,
					Mtime:      entry.Mtime,
					Ctime:      entry.Ctime,
				}

				if _, err := dst.PutWithOpts(itemCopy.Path, data, fileOpts); err != nil {
					cbMu.Lock()
					if opts.OnError != nil {
						opts.OnError(itemCopy.Path, err)
					}
					cbMu.Unlock()
					return
				}

				cbMu.Lock()
				if itemCopy.Action == ActionAdd && opts.OnAdd != nil {
					opts.OnAdd(entry)
				} else if itemCopy.Action == ActionUpdate && opts.OnUpdate != nil {
					opts.OnUpdate(entry)
				}
				cbMu.Unlock()

			case ActionDelete:
				if err := dst.Del(itemCopy.Path); err != nil {
					cbMu.Lock()
					if opts.OnError != nil {
						opts.OnError(itemCopy.Path, err)
					}
					cbMu.Unlock()
					return
				}
				cbMu.Lock()
				if opts.OnDelete != nil {
					opts.OnDelete(itemCopy.Path)
				}
				cbMu.Unlock()

			case ActionSkip:
				cbMu.Lock()
				if opts.OnSkip != nil {
					opts.OnSkip(itemCopy.Path)
				}
				cbMu.Unlock()
			}
		})
	}

	pool.Close()
	return stats, nil
}

// Diff analyzes src and dst drives and computes the minimal mirror plan.
func Diff(ctx context.Context, src Drive, dst Drive, opts *Options) ([]PlanItem, *Stats, error) {
	if opts == nil {
		opts = &Options{}
	}

	srcEntries, err := src.List(opts.Prefix)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list src drive: %w", err)
	}

	dstEntries, err := dst.List(opts.Prefix)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list dst drive: %w", err)
	}

	srcMap := make(map[string]*hyperdrive.Entry)
	for _, e := range srcEntries {
		if opts.Filter != nil && !opts.Filter(e.Path) {
			continue
		}
		srcMap[e.Path] = e
	}

	dstMap := make(map[string]*hyperdrive.Entry)
	for _, e := range dstEntries {
		if opts.Filter != nil && !opts.Filter(e.Path) {
			continue
		}
		dstMap[e.Path] = e
	}

	var plan []PlanItem
	stats := &Stats{}

	// Check additions and updates
	for p, srcEntry := range srcMap {
		dstEntry, exists := dstMap[p]
		if !exists {
			plan = append(plan, PlanItem{
				Action:   ActionAdd,
				Path:     p,
				SrcEntry: srcEntry,
			})
			stats.Added++
			stats.Bytes += srcEntry.Size
		} else if srcEntry.Size != dstEntry.Size || srcEntry.Mtime != dstEntry.Mtime || srcEntry.Executable != dstEntry.Executable {
			plan = append(plan, PlanItem{
				Action:   ActionUpdate,
				Path:     p,
				SrcEntry: srcEntry,
				DstEntry: dstEntry,
			})
			stats.Updated++
			stats.Bytes += srcEntry.Size
		} else {
			plan = append(plan, PlanItem{
				Action:   ActionSkip,
				Path:     p,
				SrcEntry: srcEntry,
				DstEntry: dstEntry,
			})
			stats.Skipped++
		}
	}

	// Check deletions if pruning enabled
	if opts.Prune {
		for p, dstEntry := range dstMap {
			if _, exists := srcMap[p]; !exists {
				plan = append(plan, PlanItem{
					Action:   ActionDelete,
					Path:     p,
					DstEntry: dstEntry,
				})
				stats.Deleted++
			}
		}
	}

	return plan, stats, nil
}

// Live continuously synchronizes changes from a watchable src drive to dst.
func Live(ctx context.Context, src WatchableDrive, dst Drive, opts *Options) error {
	// First perform an initial sync
	if _, err := Mirror(ctx, src, dst, opts); err != nil {
		return err
	}

	events := src.Watch()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case ev, ok := <-events:
			if !ok {
				return nil
			}

			if opts != nil && opts.Prefix != "" && !strings.HasPrefix(ev.Path, opts.Prefix) {
				continue
			}
			if opts != nil && opts.Filter != nil && !opts.Filter(ev.Path) {
				continue
			}

			switch ev.Type {
			case localdrive.WatchEventPut:
				if ev.Entry != nil && ev.Entry.LinkName != "" {
					if _, err := dst.Symlink(ev.Path, ev.Entry.LinkName); err != nil {
						if opts != nil && opts.OnError != nil {
							opts.OnError(ev.Path, err)
						}
						continue
					}
					if opts != nil && opts.OnUpdate != nil {
						opts.OnUpdate(ev.Entry)
					}
					continue
				}
				data, entry, err := src.Get(ev.Path)
				if err != nil {
					if opts != nil && opts.OnError != nil {
						opts.OnError(ev.Path, err)
					}
					continue
				}
				fileOpts := &hyperdrive.FileOptions{
					Executable: entry.Executable,
					Metadata:   entry.Metadata,
					Mtime:      entry.Mtime,
					Ctime:      entry.Ctime,
				}
				if _, err := dst.PutWithOpts(ev.Path, data, fileOpts); err != nil {
					if opts != nil && opts.OnError != nil {
						opts.OnError(ev.Path, err)
					}
					continue
				}
				if opts != nil && opts.OnUpdate != nil {
					opts.OnUpdate(entry)
				}
			case localdrive.WatchEventDel:
				if err := dst.Del(ev.Path); err != nil {
					if opts != nil && opts.OnError != nil {
						opts.OnError(ev.Path, err)
					}
					continue
				}
				if opts != nil && opts.OnDelete != nil {
					opts.OnDelete(ev.Path)
				}
			}
		}
	}
}

// ConcurrentPool orchestrates parallel file transfers.
type ConcurrentPool struct {
	workers int
	wg      sync.WaitGroup
	tasks   chan func()
}

// NewConcurrentPool creates a worker pool with N concurrent transfer routines.
func NewConcurrentPool(workers int) *ConcurrentPool {
	if workers <= 0 {
		workers = 4
	}
	cp := &ConcurrentPool{
		workers: workers,
		tasks:   make(chan func(), workers*4),
	}
	for i := 0; i < workers; i++ {
		cp.wg.Add(1)
		go func() {
			defer cp.wg.Done()
			for task := range cp.tasks {
				task()
			}
		}()
	}
	return cp
}

// Submit enqueues a work item.
func (cp *ConcurrentPool) Submit(task func()) {
	cp.tasks <- task
}

// Close shuts down the pool and waits for tasks to finish.
func (cp *ConcurrentPool) Close() {
	close(cp.tasks)
	cp.wg.Wait()
}
