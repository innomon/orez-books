package hyperbee

import (
	"bytes"
	"fmt"
	"sync"

	"go-pear/pkg/compactenc"
	"go-pear/pkg/hypercore"
)

const (
	// DefaultMaxKeys is the default B-Tree node branching threshold before splitting.
	DefaultMaxKeys = 16
)

// Options configures a Hyperbee instance.
type Options struct {
	MaxKeys int
	Prefix  []byte
	Version uint64
}

// Hyperbee represents a sorted, append-only B-Tree index backed by a Hypercore.
type Hyperbee struct {
	mu       sync.RWMutex
	core     *hypercore.Hypercore
	maxKeys  int
	prefix   []byte
	version  uint64
	readOnly bool
	closed   bool

	rootNode *Node
	cache    map[uint64]*Node
}

// New creates or attaches a Hyperbee B-Tree instance over a Hypercore.
func New(core *hypercore.Hypercore, opts ...Options) (*Hyperbee, error) {
	if core == nil {
		core = hypercore.New(nil, nil)
	}

	maxKeys := DefaultMaxKeys
	var prefix []byte
	var ver uint64

	if len(opts) > 0 {
		if opts[0].MaxKeys > 0 {
			maxKeys = opts[0].MaxKeys
		}
		if len(opts[0].Prefix) > 0 {
			prefix = opts[0].Prefix
		}
		ver = opts[0].Version
	}

	hb := &Hyperbee{
		core:     core,
		maxKeys:  maxKeys,
		prefix:   prefix,
		version:  ver,
		readOnly: ver > 0,
		cache:    make(map[uint64]*Node),
	}

	return hb, nil
}

// Core returns the underlying Hypercore.
func (hb *Hyperbee) Core() *hypercore.Hypercore {
	return hb.core
}

// Version returns the current block length / version of the database.
func (hb *Hyperbee) Version() uint64 {
	hb.mu.RLock()
	defer hb.mu.RUnlock()
	if hb.version > 0 {
		return hb.version
	}
	return hb.core.Length()
}

// GetHeader retrieves and decodes the metadata Header stored at Block 0.
func (hb *Hyperbee) GetHeader() (*Header, error) {
	hb.mu.RLock()
	defer hb.mu.RUnlock()

	if hb.core.Length() == 0 {
		return nil, ErrInvalidHeader
	}

	data, err := hb.core.Get(0)
	if err != nil {
		return nil, err
	}

	return DecodeHeader(data)
}

func (hb *Hyperbee) ensureHeaderLocked() error {
	if hb.core.Length() > 0 {
		return nil
	}

	hdr := &Header{
		Protocol: HeaderProtocolID,
		Version:  HeaderVersion,
		Metadata: []byte{},
	}
	sz := PreencodeHeader(hdr)
	st := compactenc.NewAllocatedState(sz)
	EncodeHeader(st, hdr)

	_, err := hb.core.Append(st.Buffer)
	return err
}

// currentRoot loads the latest root node from the Hypercore.
func (hb *Hyperbee) currentRoot() (*Node, error) {
	lenCore := hb.core.Length()
	if hb.version > 0 && hb.version < lenCore {
		lenCore = hb.version
	}
	// Block 0 is Header, root nodes start at block 1
	if lenCore <= 1 {
		return nil, nil
	}

	rootSeq := lenCore - 1
	return hb.getNode(rootSeq)
}

func (hb *Hyperbee) getNode(seq uint64) (*Node, error) {
	if n, ok := hb.cache[seq]; ok {
		return n, nil
	}

	data, err := hb.core.Get(seq)
	if err != nil {
		return nil, err
	}

	node, err := DecodeNode(data)
	if err != nil {
		return nil, err
	}

	hb.cache[seq] = node
	return node, nil
}

// Put inserts or updates a key-value entry in the B-Tree.
func (hb *Hyperbee) Put(key, value []byte) (*Entry, error) {
	hb.mu.Lock()
	defer hb.mu.Unlock()

	if hb.closed {
		return nil, ErrDatabaseClosed
	}
	if hb.readOnly {
		return nil, fmt.Errorf("hyperbee: cannot put in read-only checkout")
	}

	return hb.putLocked(key, value)
}

// PutCAS executes an atomic conditional write based on the compare-and-swap predicate.
func (hb *Hyperbee) PutCAS(key, value []byte, cas func(prev, next *Entry) bool) (*Entry, error) {
	hb.mu.Lock()
	defer hb.mu.Unlock()

	if hb.closed {
		return nil, ErrDatabaseClosed
	}
	if hb.readOnly {
		return nil, fmt.Errorf("hyperbee: cannot put in read-only checkout")
	}

	prev, _ := hb.getLocked(key)
	next := &Entry{
		Key:   key,
		Value: value,
	}

	if cas != nil && !cas(prev, next) {
		return nil, nil // Condition failed, aborted
	}

	return hb.putLocked(key, value)
}

func (hb *Hyperbee) putLocked(key, value []byte) (*Entry, error) {
	if err := hb.ensureHeaderLocked(); err != nil {
		return nil, err
	}

	fullKey := hb.prefixedKey(key)

	root, err := hb.currentRoot()
	if err != nil {
		return nil, err
	}

	// If tree is empty, create root at block 1
	if root == nil {
		nextSeq := hb.core.Length()
		newRoot := NewNode(nextSeq)
		kv := &KeyVal{Seq: nextSeq, Key: fullKey, Value: value}
		newRoot.Keys = append(newRoot.Keys, kv)

		if err := hb.saveNode(newRoot); err != nil {
			return nil, err
		}
		return &Entry{Seq: nextSeq, Key: key, Value: value}, nil
	}

	// Insert into B-Tree root
	_, entry, err := hb.insert(root, fullKey, value)
	if err != nil {
		return nil, err
	}

	return &Entry{Seq: entry.Seq, Key: key, Value: entry.Value}, nil
}

func (hb *Hyperbee) insert(node *Node, key, value []byte) (*Node, *KeyVal, error) {
	nextSeq := hb.core.Length()
	idx, exact := node.FindKeyIndex(key)

	// Update existing key
	if exact {
		newNode := &Node{
			Seq:      nextSeq,
			Keys:     make([]*KeyVal, len(node.Keys)),
			Children: make([]uint64, len(node.Children)),
		}
		copy(newNode.Keys, node.Keys)
		copy(newNode.Children, node.Children)

		kv := &KeyVal{Seq: nextSeq, Key: key, Value: value}
		newNode.Keys[idx] = kv

		if err := hb.saveNode(newNode); err != nil {
			return nil, nil, err
		}
		return newNode, kv, nil
	}

	// If leaf node, insert in position
	if node.IsLeaf() {
		newNode := &Node{
			Seq:      nextSeq,
			Keys:     make([]*KeyVal, len(node.Keys)+1),
			Children: make([]uint64, 0),
		}
		copy(newNode.Keys[:idx], node.Keys[:idx])
		kv := &KeyVal{Seq: nextSeq, Key: key, Value: value}
		newNode.Keys[idx] = kv
		copy(newNode.Keys[idx+1:], node.Keys[idx:])

		if err := hb.saveNode(newNode); err != nil {
			return nil, nil, err
		}

		// Split if exceeding capacity
		if len(newNode.Keys) > hb.maxKeys {
			promotedRoot, err := hb.splitNode(newNode)
			if err != nil {
				return nil, nil, err
			}
			return promotedRoot, kv, nil
		}
		return newNode, kv, nil
	}

	// Internal node: descend to child
	childSeq := node.Children[idx]
	childNode, err := hb.getNode(childSeq)
	if err != nil {
		return nil, nil, err
	}

	newChild, kv, err := hb.insert(childNode, key, value)
	if err != nil {
		return nil, nil, err
	}

	newNode := &Node{
		Seq:      hb.core.Length(),
		Keys:     make([]*KeyVal, len(node.Keys)),
		Children: make([]uint64, len(node.Children)),
	}
	copy(newNode.Keys, node.Keys)
	copy(newNode.Children, node.Children)
	newNode.Children[idx] = newChild.Seq

	if err := hb.saveNode(newNode); err != nil {
		return nil, nil, err
	}

	return newNode, kv, nil
}

func (hb *Hyperbee) splitNode(node *Node) (*Node, error) {
	mid := len(node.Keys) / 2
	medianKV := node.Keys[mid]

	leftSeq := hb.core.Length()
	leftNode := &Node{
		Seq:  leftSeq,
		Keys: make([]*KeyVal, mid),
	}
	copy(leftNode.Keys, node.Keys[:mid])
	if len(node.Children) > 0 {
		leftNode.Children = make([]uint64, mid+1)
		copy(leftNode.Children, node.Children[:mid+1])
	}
	if err := hb.saveNode(leftNode); err != nil {
		return nil, err
	}

	rightSeq := hb.core.Length()
	rightNode := &Node{
		Seq:  rightSeq,
		Keys: make([]*KeyVal, len(node.Keys)-mid-1),
	}
	copy(rightNode.Keys, node.Keys[mid+1:])
	if len(node.Children) > 0 {
		rightNode.Children = make([]uint64, len(node.Children)-mid-1)
		copy(rightNode.Children, node.Children[mid+1:])
	}
	if err := hb.saveNode(rightNode); err != nil {
		return nil, err
	}

	parentSeq := hb.core.Length()
	parent := &Node{
		Seq:      parentSeq,
		Keys:     []*KeyVal{medianKV},
		Children: []uint64{leftSeq, rightSeq},
	}
	if err := hb.saveNode(parent); err != nil {
		return nil, err
	}

	return parent, nil
}

func (hb *Hyperbee) saveNode(n *Node) error {
	sz := PreencodeNode(n)
	st := compactenc.NewAllocatedState(sz)
	EncodeNode(st, n)

	_, err := hb.core.Append(st.Buffer)
	if err != nil {
		return err
	}
	hb.cache[n.Seq] = n
	return nil
}

// Get retrieves an entry by key.
func (hb *Hyperbee) Get(key []byte) (*Entry, error) {
	hb.mu.RLock()
	defer hb.mu.RUnlock()

	if hb.closed {
		return nil, ErrDatabaseClosed
	}

	return hb.getLocked(key)
}

func (hb *Hyperbee) getLocked(key []byte) (*Entry, error) {
	root, err := hb.currentRoot()
	if err != nil || root == nil {
		return nil, ErrKeyNotFound
	}

	fullKey := hb.prefixedKey(key)
	curr := root

	for curr != nil {
		idx, exact := curr.FindKeyIndex(fullKey)
		if exact {
			kv := curr.Keys[idx]
			if kv.Value == nil {
				return nil, ErrKeyNotFound // Tombstone
			}
			return &Entry{
				Seq:   kv.Seq,
				Key:   bytes.TrimPrefix(kv.Key, hb.prefix),
				Value: kv.Value,
			}, nil
		}

		if curr.IsLeaf() {
			break
		}
		childSeq := curr.Children[idx]
		child, err := hb.getNode(childSeq)
		if err != nil {
			return nil, err
		}
		curr = child
	}

	return nil, ErrKeyNotFound
}

// Del deletes a key by writing a tombstone entry (nil value).
func (hb *Hyperbee) Del(key []byte) (*Entry, error) {
	return hb.Put(key, nil)
}

func (hb *Hyperbee) prefixedKey(key []byte) []byte {
	if len(hb.prefix) == 0 {
		return key
	}
	res := make([]byte, len(hb.prefix)+len(key))
	copy(res, hb.prefix)
	copy(res[len(hb.prefix):], key)
	return res
}

// Checkout returns a read-only historic snapshot of the database at a specific block version.
func (hb *Hyperbee) Checkout(version uint64) (*Hyperbee, error) {
	return New(hb.core, Options{
		MaxKeys: hb.maxKeys,
		Prefix:  hb.prefix,
		Version: version,
	})
}

// Snapshot returns a point-in-time read-only copy at the current version.
func (hb *Hyperbee) Snapshot() (*Hyperbee, error) {
	return hb.Checkout(hb.Version())
}

// Sub returns a namespaced sub-database sharing the same underlying core.
func (hb *Hyperbee) Sub(prefix string) *Hyperbee {
	subPrefix := append(append([]byte(nil), hb.prefix...), []byte(prefix)...)
	return &Hyperbee{
		core:     hb.core,
		maxKeys:  hb.maxKeys,
		prefix:   subPrefix,
		version:  hb.version,
		readOnly: hb.readOnly,
		cache:    hb.cache,
	}
}

// Close closes the Hyperbee instance.
func (hb *Hyperbee) Close() error {
	hb.mu.Lock()
	defer hb.mu.Unlock()
	hb.closed = true
	return nil
}
