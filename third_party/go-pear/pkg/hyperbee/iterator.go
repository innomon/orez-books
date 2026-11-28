package hyperbee

import (
	"bytes"
	"sort"
)

// RangeOptions specifies bounds and sorting for range scans.
type RangeOptions struct {
	GTE     []byte
	GT      []byte
	LTE     []byte
	LT      []byte
	Reverse bool
	Limit   int
}

// Iterator provides sequential in-order traversal over key-value entries in Hyperbee.
type Iterator struct {
	entries []*Entry
	index   int
}

// CreateReadStream returns an Iterator configured with the given range options.
func (hb *Hyperbee) CreateReadStream(opts ...RangeOptions) *Iterator {
	var opt RangeOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	hb.mu.RLock()
	defer hb.mu.RUnlock()

	var allEntries []*Entry
	if root, err := hb.currentRoot(); err == nil && root != nil {
		hb.collectEntries(root, &allEntries)
	}

	// Filter entries based on range options
	var filtered []*Entry
	for _, e := range allEntries {
		if e.Value == nil {
			continue // Skip tombstones
		}

		if len(opt.GTE) > 0 && bytes.Compare(e.Key, opt.GTE) < 0 {
			continue
		}
		if len(opt.GT) > 0 && bytes.Compare(e.Key, opt.GT) <= 0 {
			continue
		}
		if len(opt.LTE) > 0 && bytes.Compare(e.Key, opt.LTE) > 0 {
			continue
		}
		if len(opt.LT) > 0 && bytes.Compare(e.Key, opt.LT) >= 0 {
			continue
		}

		filtered = append(filtered, e)
	}

	// Sort filtered entries
	sort.Slice(filtered, func(i, j int) bool {
		cmp := bytes.Compare(filtered[i].Key, filtered[j].Key)
		if opt.Reverse {
			return cmp > 0
		}
		return cmp < 0
	})

	if opt.Limit > 0 && len(filtered) > opt.Limit {
		filtered = filtered[:opt.Limit]
	}

	return &Iterator{
		entries: filtered,
		index:   0,
	}
}

func (hb *Hyperbee) collectEntries(node *Node, out *[]*Entry) {
	if node == nil {
		return
	}

	for _, kv := range node.Keys {
		if bytes.HasPrefix(kv.Key, hb.prefix) {
			cleanKey := bytes.TrimPrefix(kv.Key, hb.prefix)
			*out = append(*out, &Entry{
				Seq:   kv.Seq,
				Key:   cleanKey,
				Value: kv.Value,
			})
		}
	}

	for _, childSeq := range node.Children {
		child, err := hb.getNode(childSeq)
		if err == nil {
			hb.collectEntries(child, out)
		}
	}
}

// Next returns the next Entry or nil if exhausted.
func (it *Iterator) Next() *Entry {
	if it.index >= len(it.entries) {
		return nil
	}
	e := it.entries[it.index]
	it.index++
	return e
}

// HasNext returns true if more entries are available.
func (it *Iterator) HasNext() bool {
	return it.index < len(it.entries)
}
