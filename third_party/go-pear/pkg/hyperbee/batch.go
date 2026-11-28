package hyperbee

import (
	"errors"
	"sync"
)

var (
	ErrBatchCommitted = errors.New("hyperbee: batch already committed")
)

type batchOp struct {
	key   []byte
	value []byte
	isDel bool
}

// Batch allows atomic multi-key operations committed together to the Hyperbee tree.
type Batch struct {
	mu        sync.Mutex
	hb        *Hyperbee
	ops       []batchOp
	committed bool
}

// Batch starts a new atomic batch operation.
func (hb *Hyperbee) Batch() *Batch {
	return &Batch{
		hb:  hb,
		ops: make([]batchOp, 0),
	}
}

// Put buffers a put operation in the batch.
func (b *Batch) Put(key, value []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.committed {
		return ErrBatchCommitted
	}
	b.ops = append(b.ops, batchOp{
		key:   append([]byte(nil), key...),
		value: append([]byte(nil), value...),
		isDel: false,
	})
	return nil
}

// Del buffers a delete operation in the batch.
func (b *Batch) Del(key []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.committed {
		return ErrBatchCommitted
	}
	b.ops = append(b.ops, batchOp{
		key:   append([]byte(nil), key...),
		value: nil,
		isDel: true,
	})
	return nil
}

// Flush commits all buffered operations sequentially to the Hyperbee index.
func (b *Batch) Flush() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.committed {
		return ErrBatchCommitted
	}

	for _, op := range b.ops {
		if op.isDel {
			if _, err := b.hb.Del(op.key); err != nil {
				return err
			}
		} else {
			if _, err := b.hb.Put(op.key, op.value); err != nil {
				return err
			}
		}
	}

	b.committed = true
	return nil
}
