package hyperbee

import (
	"bytes"
)

// DiffEntry represents a key difference between two Hyperbee versions.
type DiffEntry struct {
	Left  *Entry `json:"left,omitempty"`
	Right *Entry `json:"right,omitempty"`
}

// DiffIterator iterates over differences between two Hyperbee versions.
type DiffIterator struct {
	diffs []*DiffEntry
	index int
}

// Next returns the next DiffEntry or nil if exhausted.
func (it *DiffIterator) Next() *DiffEntry {
	if it.index >= len(it.diffs) {
		return nil
	}
	d := it.diffs[it.index]
	it.index++
	return d
}

// HasNext returns true if there are more differences available.
func (it *DiffIterator) HasNext() bool {
	return it.index < len(it.diffs)
}

// CreateDiffStream generates an iterator over the difference between this Hyperbee and another version.
func (hb *Hyperbee) CreateDiffStream(other *Hyperbee, opts ...RangeOptions) *DiffIterator {
	leftIt := hb.CreateReadStream(opts...)
	rightIt := other.CreateReadStream(opts...)

	leftMap := make(map[string]*Entry)
	for leftIt.HasNext() {
		e := leftIt.Next()
		leftMap[string(e.Key)] = e
	}

	rightMap := make(map[string]*Entry)
	for rightIt.HasNext() {
		e := rightIt.Next()
		rightMap[string(e.Key)] = e
	}

	var diffs []*DiffEntry
	seen := make(map[string]bool)

	for k, lEntry := range leftMap {
		seen[k] = true
		rEntry, ok := rightMap[k]
		if !ok {
			// Removed in right
			diffs = append(diffs, &DiffEntry{Left: lEntry, Right: nil})
		} else if !bytes.Equal(lEntry.Value, rEntry.Value) {
			// Modified
			diffs = append(diffs, &DiffEntry{Left: lEntry, Right: rEntry})
		}
	}

	for k, rEntry := range rightMap {
		if !seen[k] {
			// Added in right
			diffs = append(diffs, &DiffEntry{Left: nil, Right: rEntry})
		}
	}

	return &DiffIterator{
		diffs: diffs,
		index: 0,
	}
}

// HistoryEntry represents a single mutation step in Hyperbee history.
type HistoryEntry struct {
	Seq   uint64
	Entry *Entry
	IsDel bool
}

// HistoryIterator sequentially yields historical block mutations.
type HistoryIterator struct {
	entries []*HistoryEntry
	index   int
}

// Next returns the next HistoryEntry or nil if exhausted.
func (it *HistoryIterator) Next() *HistoryEntry {
	if it.index >= len(it.entries) {
		return nil
	}
	e := it.entries[it.index]
	it.index++
	return e
}

// HasNext returns true if more history items are available.
func (it *HistoryIterator) HasNext() bool {
	return it.index < len(it.entries)
}

// CreateHistoryStream returns an iterator that traverses historic changes from the beginning.
func (hb *Hyperbee) CreateHistoryStream(opts ...RangeOptions) *HistoryIterator {
	hb.mu.RLock()
	defer hb.mu.RUnlock()

	lenCore := hb.core.Length()
	var history []*HistoryEntry

	// Block 0 is Header, nodes start at block 1
	for i := uint64(1); i < lenCore; i++ {
		node, err := hb.getNode(i)
		if err != nil {
			continue
		}

		for _, kv := range node.Keys {
			if kv.Seq == i {
				cleanKey := bytes.TrimPrefix(kv.Key, hb.prefix)
				isDel := kv.Value == nil
				history = append(history, &HistoryEntry{
					Seq: kv.Seq,
					Entry: &Entry{
						Seq:   kv.Seq,
						Key:   cleanKey,
						Value: kv.Value,
					},
					IsDel: isDel,
				})
			}
		}
	}

	return &HistoryIterator{
		entries: history,
		index:   0,
	}
}
