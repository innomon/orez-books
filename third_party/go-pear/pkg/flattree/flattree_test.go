package flattree

import (
	"reflect"
	"testing"
)

func TestFlatTreeArithmetic(t *testing.T) {
	// Leaves (Depth 0)
	leaves := []uint64{0, 2, 4, 6, 8, 10, 12, 14}
	for i, leaf := range leaves {
		if !IsLeaf(leaf) {
			t.Errorf("expected %d to be leaf", leaf)
		}
		if IsParent(leaf) {
			t.Errorf("expected %d to not be parent", leaf)
		}
		if Depth(leaf) != 0 {
			t.Errorf("expected Depth(%d)=0, got %d", leaf, Depth(leaf))
		}
		if Offset(leaf) != uint64(i) {
			t.Errorf("expected Offset(%d)=%d, got %d", leaf, i, Offset(leaf))
		}
		if Index(0, uint64(i)) != leaf {
			t.Errorf("expected Index(0, %d)=%d, got %d", i, leaf, Index(0, uint64(i)))
		}
	}

	// Depth 1: parents of adjacent pairs
	// (0,2)->1, (4,6)->5, (8,10)->9, (12,14)->13
	parentsD1 := []uint64{1, 5, 9, 13}
	for i, p := range parentsD1 {
		if !IsParent(p) {
			t.Errorf("expected %d to be parent", p)
		}
		if Depth(p) != 1 {
			t.Errorf("expected Depth(%d)=1, got %d", p, Depth(p))
		}
		if Offset(p) != uint64(i) {
			t.Errorf("expected Offset(%d)=%d, got %d", p, i, Offset(p))
		}
	}

	// Depth 2: parents of depth 1 pairs
	// (1,5)->3, (9,13)->11
	parentsD2 := []uint64{3, 11}
	for i, p := range parentsD2 {
		if Depth(p) != 2 {
			t.Errorf("expected Depth(%d)=2, got %d", p, Depth(p))
		}
		if Offset(p) != uint64(i) {
			t.Errorf("expected Offset(%d)=%d, got %d", p, i, Offset(p))
		}
	}

	// Depth 3: parent of (3,11)->7
	if Depth(7) != 3 || Offset(7) != 0 {
		t.Errorf("expected Depth(7)=3, Offset(7)=0, got d=%d, off=%d", Depth(7), Offset(7))
	}
}

func TestParentsAndChildren(t *testing.T) {
	// Parents of leaves
	if Parent(0) != 1 || Parent(2) != 1 {
		t.Errorf("expected parent(0)=1, parent(2)=1, got %d, %d", Parent(0), Parent(2))
	}
	if Parent(4) != 5 || Parent(6) != 5 {
		t.Errorf("expected parent(4)=5, parent(6)=5, got %d, %d", Parent(4), Parent(6))
	}
	if Parent(1) != 3 || Parent(5) != 3 {
		t.Errorf("expected parent(1)=3, parent(5)=3, got %d, %d", Parent(1), Parent(5))
	}
	if Parent(3) != 7 || Parent(11) != 7 {
		t.Errorf("expected parent(3)=7, parent(11)=7, got %d, %d", Parent(3), Parent(11))
	}

	// Children of node 3 (Depth 2) -> left: 1, right: 5
	left, right, err := Children(3)
	if err != nil || left != 1 || right != 5 {
		t.Errorf("expected children of 3 to be (1, 5), got (%d, %d, %v)", left, right, err)
	}

	// Children of node 7 (Depth 3) -> left: 3, right: 11
	left, right, err = Children(7)
	if err != nil || left != 3 || right != 11 {
		t.Errorf("expected children of 7 to be (3, 11), got (%d, %d, %v)", left, right, err)
	}

	// Children of leaf must error
	_, _, err = Children(0)
	if err != ErrLeafHasNoChildren {
		t.Errorf("expected ErrLeafHasNoChildren for leaf, got %v", err)
	}
}

func TestSiblingsAndSpans(t *testing.T) {
	if Sibling(0) != 2 || Sibling(2) != 0 {
		t.Errorf("expected Sibling(0)=2, Sibling(2)=0")
	}
	if Sibling(1) != 5 || Sibling(5) != 1 {
		t.Errorf("expected Sibling(1)=5, Sibling(5)=1")
	}

	// Spans for node 3 covers leaves [0..6] (indices 0, 2, 4, 6)
	leftLeaf, rightLeaf := Spans(3)
	if leftLeaf != 0 || rightLeaf != 6 {
		t.Errorf("expected Spans(3)=(0, 6), got (%d, %d)", leftLeaf, rightLeaf)
	}

	// Spans for leaf is leaf itself
	l, r := Spans(4)
	if l != 4 || r != 4 {
		t.Errorf("expected Spans(4)=(4, 4), got (%d, %d)", l, r)
	}
}

func TestFullRoots(t *testing.T) {
	testCases := []struct {
		blockCount uint64
		expected   []uint64
	}{
		{0, nil},
		{1, []uint64{0}},
		{2, []uint64{1}},
		{3, []uint64{1, 4}},
		{4, []uint64{3}},
		{5, []uint64{3, 8}},
		{6, []uint64{3, 9}},
		{7, []uint64{3, 9, 12}},
		{8, []uint64{7}},
		{9, []uint64{7, 16}},
	}

	for _, tc := range testCases {
		roots := FullRoots(tc.blockCount)
		if !reflect.DeepEqual(roots, tc.expected) {
			t.Errorf("FullRoots(%d): expected %v, got %v", tc.blockCount, tc.expected, roots)
		}
	}
}

func TestIterator(t *testing.T) {
	it := NewIterator()
	if it.Index() != 0 || it.Depth() != 0 || it.Offset() != 0 || !it.IsLeaf() {
		t.Fatalf("unexpected initial state: index=%d, depth=%d, offset=%d", it.Index(), it.Depth(), it.Offset())
	}

	// Move to parent: 0 -> 1
	p := it.Parent()
	if p != 1 || it.Depth() != 1 || it.Offset() != 0 {
		t.Errorf("expected parent=1, depth=1, got %d, %d", p, it.Depth())
	}

	// Move to sibling: 1 -> 5
	sib := it.Sibling()
	if sib != 5 || it.Offset() != 1 {
		t.Errorf("expected sibling=5, got %d, offset=%d", sib, it.Offset())
	}

	// Move to left child: 5 -> 4
	lc, err := it.LeftChild()
	if err != nil || lc != 4 || !it.IsLeaf() {
		t.Errorf("expected left child=4, got %d, %v", lc, err)
	}

	// Move to right child: 5 -> 5's right child is 6
	it.Seek(5)
	rc, err := it.RightChild()
	if err != nil || rc != 6 || !it.IsLeaf() {
		t.Errorf("expected right child=6, got %d, %v", rc, err)
	}

	// Child of leaf should fail
	_, err = it.RightChild()
	if err != ErrLeafHasNoChildren {
		t.Errorf("expected error on leaf right child, got %v", err)
	}

	// Next leaf: 4 -> 6
	it.Seek(4)
	nl := it.NextLeaf()
	if nl != 6 {
		t.Errorf("expected next leaf=6, got %d", nl)
	}

	// Next leaf from internal parent node 1 (covers leaves 0..2) -> 4
	it.Seek(1)
	nl = it.NextLeaf()
	if nl != 4 {
		t.Errorf("expected next leaf from node 1 to be 4, got %d", nl)
	}

	// Prev leaf: 6 -> 4
	it.Seek(6)
	pl, err := it.PrevLeaf()
	if err != nil || pl != 4 {
		t.Errorf("expected prev leaf=4, got %d, %v", pl, err)
	}

	// Prev leaf from internal node 5 (covers 4..6) -> 2
	it.Seek(5)
	pl, err = it.PrevLeaf()
	if err != nil || pl != 2 {
		t.Errorf("expected prev leaf from node 5 to be 2, got %d, %v", pl, err)
	}

	// Prev leaf from node 1 (covers 0..2) -> error (0 is first leaf)
	it.Seek(1)
	_, err = it.PrevLeaf()
	if err == nil {
		t.Errorf("expected error for prev leaf from node 1")
	}

	// Prev leaf below 0 should fail
	it.Seek(0)
	_, err = it.PrevLeaf()
	if err == nil {
		t.Errorf("expected error navigating prev leaf from 0")
	}
}
