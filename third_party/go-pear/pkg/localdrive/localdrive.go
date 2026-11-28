package localdrive

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"go-pear/pkg/hyperdrive"
)

var (
	// ErrFileNotFound is returned when requesting a path that does not exist.
	ErrFileNotFound = errors.New("localdrive: file not found")
	// ErrIsDirectory is returned when attempting file read on a directory.
	ErrIsDirectory = errors.New("localdrive: path is a directory")
	// ErrPathEscapesRoot is returned when a path attempts directory traversal outside root.
	ErrPathEscapesRoot = errors.New("localdrive: path escapes root directory")
	// ErrSymlinkLoop is returned when a cyclic symlink loop is encountered.
	ErrSymlinkLoop = errors.New("localdrive: symlink loop detected")
)

const maxSymlinkHops = 40

// WatchEventType indicates the type of filesystem change.
type WatchEventType string

const (
	WatchEventPut WatchEventType = "put"
	WatchEventDel WatchEventType = "del"
)

// WatchEvent represents a file modification event.
type WatchEvent struct {
	Type  WatchEventType    `json:"type"`
	Path  string            `json:"path"`
	Entry *hyperdrive.Entry `json:"entry,omitempty"`
}

// LocalDrive implements the universal Drive interface over a local POSIX filesystem directory.
type LocalDrive struct {
	mu       sync.RWMutex
	root     string
	watchers []chan WatchEvent
}

// New creates a new LocalDrive rooted at the specified directory path.
func New(root string) (*LocalDrive, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve absolute root: %w", err)
	}

	if err := os.MkdirAll(absRoot, 0755); err != nil {
		return nil, fmt.Errorf("failed to create root directory: %w", err)
	}

	return &LocalDrive{
		root:     absRoot,
		watchers: make([]chan WatchEvent, 0),
	}, nil
}

// Root returns the absolute root filesystem path.
func (d *LocalDrive) Root() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.root
}

func (d *LocalDrive) resolveDiskPath(filePath string) (string, error) {
	norm := hyperdrive.NormalizePath(filePath)
	rel := strings.TrimPrefix(norm, "/")

	full := filepath.Join(d.root, rel)
	cleanFull := filepath.Clean(full)

	if !strings.HasPrefix(cleanFull, d.root+string(filepath.Separator)) && cleanFull != d.root {
		return "", ErrPathEscapesRoot
	}
	return cleanFull, nil
}

func (d *LocalDrive) toDrivePath(diskPath string) (string, error) {
	rel, err := filepath.Rel(d.root, diskPath)
	if err != nil {
		return "", err
	}
	return hyperdrive.NormalizePath(filepath.ToSlash(rel)), nil
}

// Stat retrieves the metadata Entry for a file or symlink.
func (d *LocalDrive) Stat(filePath string) (*hyperdrive.Entry, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	diskPath, err := d.resolveDiskPath(filePath)
	if err != nil {
		return nil, err
	}

	lInfo, err := os.Lstat(diskPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrFileNotFound
		}
		return nil, err
	}

	normPath := hyperdrive.NormalizePath(filePath)
	if lInfo.Mode()&os.ModeSymlink != 0 {
		linkTarget, err := os.Readlink(diskPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read symlink: %w", err)
		}
		return &hyperdrive.Entry{
			Path:     normPath,
			LinkName: filepath.ToSlash(linkTarget),
			Mtime:    lInfo.ModTime().Unix(),
			Ctime:    lInfo.ModTime().Unix(),
		}, nil
	}

	if lInfo.IsDir() {
		return nil, ErrIsDirectory
	}

	isExec := lInfo.Mode().Perm()&0111 != 0
	return &hyperdrive.Entry{
		Path:       normPath,
		Executable: isExec,
		Size:       uint64(lInfo.Size()),
		Mtime:      lInfo.ModTime().Unix(),
		Ctime:      lInfo.ModTime().Unix(),
	}, nil
}

// Get reads the complete contents of a file along with its metadata entry.
func (d *LocalDrive) Get(filePath string) ([]byte, *hyperdrive.Entry, error) {
	return d.getWithDepth(filePath, 0, make(map[string]bool))
}

func (d *LocalDrive) getWithDepth(filePath string, depth int, visited map[string]bool) ([]byte, *hyperdrive.Entry, error) {
	if depth > maxSymlinkHops || visited[filePath] {
		return nil, nil, ErrSymlinkLoop
	}
	visited[filePath] = true

	entry, err := d.Stat(filePath)
	if err != nil {
		return nil, nil, err
	}

	if entry.LinkName != "" {
		// Follow symlink
		return d.getWithDepth(entry.LinkName, depth+1, visited)
	}

	diskPath, err := d.resolveDiskPath(filePath)
	if err != nil {
		return nil, nil, err
	}

	data, err := os.ReadFile(diskPath)
	if err != nil {
		return nil, nil, err
	}

	return data, entry, nil
}

// Put writes file content with optional executable permission into the drive.
func (d *LocalDrive) Put(filePath string, content []byte, executable bool) (*hyperdrive.Entry, error) {
	return d.PutWithOpts(filePath, content, &hyperdrive.FileOptions{
		Executable: executable,
		Mtime:      time.Now().Unix(),
		Ctime:      time.Now().Unix(),
	})
}

// PutWithOpts writes file content into local filesystem and returns metadata entry.
func (d *LocalDrive) PutWithOpts(filePath string, content []byte, opts *hyperdrive.FileOptions) (*hyperdrive.Entry, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	diskPath, err := d.resolveDiskPath(filePath)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(diskPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create parent dir: %w", err)
	}

	mode := os.FileMode(0644)
	if opts != nil && opts.Executable {
		mode = 0755
	}

	if err := os.WriteFile(diskPath, content, mode); err != nil {
		return nil, fmt.Errorf("failed to write local file: %w", err)
	}

	if opts != nil && opts.Mtime > 0 {
		mtime := time.Unix(opts.Mtime, 0)
		_ = os.Chtimes(diskPath, mtime, mtime)
	}

	normPath := hyperdrive.NormalizePath(filePath)
	entry := &hyperdrive.Entry{
		Path:       normPath,
		Executable: opts != nil && opts.Executable,
		Size:       uint64(len(content)),
		Metadata:   opts.Metadata,
		Mtime:      time.Now().Unix(),
		Ctime:      time.Now().Unix(),
	}
	if opts != nil && opts.Mtime > 0 {
		entry.Mtime = opts.Mtime
		entry.Ctime = opts.Mtime
	}

	d.emitEvent(WatchEvent{Type: WatchEventPut, Path: normPath, Entry: entry})
	return entry, nil
}

// Symlink creates a local symbolic link from linkPath pointing to targetPath.
func (d *LocalDrive) Symlink(linkPath string, targetPath string) (*hyperdrive.Entry, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	diskLink, err := d.resolveDiskPath(linkPath)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(diskLink), 0755); err != nil {
		return nil, fmt.Errorf("failed to create parent dir: %w", err)
	}

	_ = os.Remove(diskLink)
	if err := os.Symlink(filepath.FromSlash(targetPath), diskLink); err != nil {
		return nil, fmt.Errorf("failed to create symlink: %w", err)
	}

	normLink := hyperdrive.NormalizePath(linkPath)
	now := time.Now().Unix()
	entry := &hyperdrive.Entry{
		Path:     normLink,
		LinkName: hyperdrive.NormalizePath(targetPath),
		Mtime:    now,
		Ctime:    now,
	}

	d.emitEvent(WatchEvent{Type: WatchEventPut, Path: normLink, Entry: entry})
	return entry, nil
}

// Del removes a local file or symlink.
func (d *LocalDrive) Del(filePath string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	diskPath, err := d.resolveDiskPath(filePath)
	if err != nil {
		return err
	}

	if _, err := os.Lstat(diskPath); err != nil {
		if os.IsNotExist(err) {
			return ErrFileNotFound
		}
		return err
	}

	if err := os.Remove(diskPath); err != nil {
		return err
	}

	normPath := hyperdrive.NormalizePath(filePath)
	d.emitEvent(WatchEvent{Type: WatchEventDel, Path: normPath})
	return nil
}

// List recursively walks the local directory under the given prefix and returns all file entries.
func (d *LocalDrive) List(prefix string) ([]*hyperdrive.Entry, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	normPrefix := hyperdrive.NormalizePath(prefix)
	if normPrefix == "/" {
		normPrefix = ""
	}

	var entries []*hyperdrive.Entry
	err := filepath.WalkDir(d.root, func(path string, de fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == d.root || de.IsDir() {
			return nil
		}

		drivePath, err := d.toDrivePath(path)
		if err != nil {
			return nil
		}

		if normPrefix != "" && !strings.HasPrefix(drivePath, normPrefix) {
			return nil
		}

		info, err := de.Info()
		if err != nil {
			return nil
		}

		entry := &hyperdrive.Entry{
			Path:       drivePath,
			Executable: info.Mode().Perm()&0111 != 0,
			Size:       uint64(info.Size()),
			Mtime:      info.ModTime().Unix(),
			Ctime:      info.ModTime().Unix(),
		}

		if de.Type()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err == nil {
				entry.LinkName = filepath.ToSlash(target)
			}
		}

		entries = append(entries, entry)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk localdrive: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})

	return entries, nil
}

// ReadDir returns the immediate non-recursive file entries inside dirPath.
func (d *LocalDrive) ReadDir(dirPath string) ([]*hyperdrive.Entry, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	diskDir, err := d.resolveDiskPath(dirPath)
	if err != nil {
		return nil, err
	}

	dirEntries, err := os.ReadDir(diskDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrFileNotFound
		}
		return nil, err
	}

	normDir := hyperdrive.NormalizePath(dirPath)
	var entries []*hyperdrive.Entry

	for _, de := range dirEntries {
		info, err := de.Info()
		if err != nil {
			continue
		}

		childDrivePath := hyperdrive.NormalizePath(filepath.ToSlash(filepath.Join(normDir, de.Name())))
		entry := &hyperdrive.Entry{
			Path:       childDrivePath,
			Executable: info.Mode().Perm()&0111 != 0,
			Size:       uint64(info.Size()),
			Mtime:      info.ModTime().Unix(),
			Ctime:      info.ModTime().Unix(),
		}
		if de.Type()&os.ModeSymlink != 0 {
			target, err := os.Readlink(filepath.Join(diskDir, de.Name()))
			if err == nil {
				entry.LinkName = filepath.ToSlash(target)
			}
		}
		entries = append(entries, entry)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})

	return entries, nil
}

// CreateReadStream returns an io.ReadCloser for the local file.
func (d *LocalDrive) CreateReadStream(filePath string) (io.ReadCloser, *hyperdrive.Entry, error) {
	return d.createReadStreamWithDepth(filePath, 0, make(map[string]bool))
}

func (d *LocalDrive) createReadStreamWithDepth(filePath string, depth int, visited map[string]bool) (io.ReadCloser, *hyperdrive.Entry, error) {
	if depth > maxSymlinkHops || visited[filePath] {
		return nil, nil, ErrSymlinkLoop
	}
	visited[filePath] = true

	entry, err := d.Stat(filePath)
	if err != nil {
		return nil, nil, err
	}

	if entry.LinkName != "" {
		return d.createReadStreamWithDepth(entry.LinkName, depth+1, visited)
	}

	diskPath, err := d.resolveDiskPath(filePath)
	if err != nil {
		return nil, nil, err
	}

	f, err := os.Open(diskPath)
	if err != nil {
		return nil, nil, err
	}

	return f, entry, nil
}

// localWriteStream wraps an os.File for streaming writes.
type localWriteStream struct {
	drive    *LocalDrive
	filePath string
	opts     *hyperdrive.FileOptions
	file     *os.File
	closed   bool
	mu       sync.Mutex
}

// CreateWriteStream returns a streaming io.WriteCloser for writing to a local file.
func (d *LocalDrive) CreateWriteStream(filePath string, opts *hyperdrive.FileOptions) (io.WriteCloser, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	diskPath, err := d.resolveDiskPath(filePath)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(diskPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create parent dir: %w", err)
	}

	f, err := os.Create(diskPath)
	if err != nil {
		return nil, err
	}

	if opts != nil && opts.Executable {
		_ = f.Chmod(0755)
	}

	return &localWriteStream{
		drive:    d,
		filePath: hyperdrive.NormalizePath(filePath),
		opts:     opts,
		file:     f,
	}, nil
}

func (w *localWriteStream) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return 0, io.ErrClosedPipe
	}
	return w.file.Write(p)
}

func (w *localWriteStream) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	w.closed = true

	if err := w.file.Close(); err != nil {
		return err
	}

	entry, err := w.drive.Stat(w.filePath)
	if err == nil {
		w.drive.emitEvent(WatchEvent{Type: WatchEventPut, Path: w.filePath, Entry: entry})
	}
	return nil
}

// Watch registers an event listener channel for file changes.
func (d *LocalDrive) Watch() <-chan WatchEvent {
	d.mu.Lock()
	defer d.mu.Unlock()

	ch := make(chan WatchEvent, 64)
	d.watchers = append(d.watchers, ch)
	return ch
}

func (d *LocalDrive) emitEvent(event WatchEvent) {
	for _, ch := range d.watchers {
		select {
		case ch <- event:
		default:
		}
	}
}
