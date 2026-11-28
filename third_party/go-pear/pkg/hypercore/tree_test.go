package hypercore

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
)

func TestHashesDeterministic(t *testing.T) {
	data := []byte("hello hypercore")
	h1 := LeafHash(data)
	h2 := LeafHash(data)

	if h1 != h2 {
		t.Fatalf("expected LeafHash to be deterministic")
	}

	p1 := ParentHash(uint64(len(data)*2), h1, h2)
	p2 := ParentHash(uint64(len(data)*2), h1, h2)

	if p1 != p2 {
		t.Fatalf("expected ParentHash to be deterministic")
	}
}

func TestTreeAppendAndRoots(t *testing.T) {
	tree := NewTree()

	// Append 1 block
	n0, err := tree.Append([]byte("block 0"))
	if err != nil {
		t.Fatalf("Append(0) failed: %v", err)
	}
	if n0.Index != 0 || tree.Length() != 1 || len(tree.Roots()) != 1 {
		t.Errorf("unexpected state after block 0: index=%d, roots=%d", n0.Index, len(tree.Roots()))
	}

	// Append block 1 -> forms parent at index 1
	n1, err := tree.Append([]byte("block 1"))
	if err != nil {
		t.Fatalf("Append(1) failed: %v", err)
	}
	if n1.Index != 2 || tree.Length() != 2 {
		t.Errorf("unexpected state after block 1")
	}
	roots := tree.Roots()
	if len(roots) != 1 || roots[0].Index != 1 {
		t.Errorf("expected 1 root at index 1, got roots=%v", roots)
	}

	// Append block 2 -> roots: index 1 and index 4
	n2, err := tree.Append([]byte("block 2"))
	if err != nil {
		t.Fatalf("Append(2) failed: %v", err)
	}
	if n2.Index != 4 || tree.Length() != 3 {
		t.Errorf("unexpected state after block 2")
	}
	roots = tree.Roots()
	if len(roots) != 2 || roots[0].Index != 1 || roots[1].Index != 4 {
		t.Errorf("expected roots [1, 4], got roots=%v", roots)
	}

	// Append block 3 -> collapses to single root at index 3
	n3, err := tree.Append([]byte("block 3"))
	if err != nil {
		t.Fatalf("Append(3) failed: %v", err)
	}
	if n3.Index != 6 || tree.Length() != 4 {
		t.Errorf("unexpected state after block 3")
	}
	roots = tree.Roots()
	if len(roots) != 1 || roots[0].Index != 3 {
		t.Errorf("expected 1 root at index 3, got roots=%v", roots)
	}

	// Test GetNode
	node, ok := tree.GetNode(3)
	if !ok || node.Index != 3 {
		t.Errorf("expected GetNode(3) to succeed, got %v, %v", node, ok)
	}
	_, ok = tree.GetNode(999)
	if ok {
		t.Errorf("expected GetNode(999) to return false")
	}
}

func TestTreeProofAndVerify(t *testing.T) {
	tree := NewTree()

	blocks := [][]byte{
		[]byte("block #0 data"),
		[]byte("block #1 data"),
		[]byte("block #2 data"),
		[]byte("block #3 data"),
		[]byte("block #4 data"),
		[]byte("block #5 data"),
		[]byte("block #6 data"),
	}

	var nodes []*Node
	for _, b := range blocks {
		n, err := tree.Append(b)
		if err != nil {
			t.Fatalf("Append failed: %v", err)
		}
		nodes = append(nodes, n)
	}

	// Verify proofs for all blocks
	for i, node := range nodes {
		proof, err := tree.Proof(uint64(i))
		if err != nil {
			t.Fatalf("Proof(%d) failed: %v", i, err)
		}

		if !tree.Verify(node, proof) {
			t.Errorf("Verify failed for block %d", i)
		}

		// Verify that tampering with node hash fails verification
		tampered := *node
		tampered.Hash[0] ^= 0xff
		if tree.Verify(&tampered, proof) {
			t.Errorf("expected tampered node to fail verification")
		}

		// Verify that empty/tampered proof fails
		if len(proof) > 0 {
			tamperedProof := make([]*Node, len(proof))
			copy(tamperedProof, proof)
			tamperedNode := *proof[0]
			tamperedNode.Hash[0] ^= 0xff
			tamperedProof[0] = &tamperedNode
			if tree.Verify(node, tamperedProof) {
				t.Errorf("expected tampered proof to fail verification")
			}
		}
	}

	// Out of bounds proof
	_, err := tree.Proof(100)
	if err != ErrBlockNotFound {
		t.Errorf("expected ErrBlockNotFound for proof out of bounds, got %v", err)
	}
}

func TestTreeConcurrency(t *testing.T) {
	tree := NewTree()
	var wg sync.WaitGroup

	numWriters := 10
	blocksPerWriter := 20

	for w := 0; w < numWriters; w++ {
		wg.Add(1)
		go func(writerID int) {
			defer wg.Done()
			for b := 0; b < blocksPerWriter; b++ {
				data := []byte(fmt.Sprintf("writer-%d-block-%d", writerID, b))
				_, err := tree.Append(data)
				if err != nil {
					t.Errorf("concurrent append failed: %v", err)
				}
				_ = tree.Roots()
				_ = tree.Length()
				_ = tree.ByteLength()
			}
		}(w)
	}

	wg.Wait()

	expectedTotal := uint64(numWriters * blocksPerWriter)
	if tree.Length() != expectedTotal {
		t.Errorf("expected total length %d, got %d", expectedTotal, tree.Length())
	}
}

func TestNodeString(t *testing.T) {
	n := &Node{
		Index: 3,
		Size:  128,
		Hash:  [32]byte{0xaa, 0xbb, 0xcc, 0xdd},
	}
	s := n.String()
	if !bytes.Contains([]byte(s), []byte("index=3")) {
		t.Errorf("unexpected node string: %s", s)
	}
}
