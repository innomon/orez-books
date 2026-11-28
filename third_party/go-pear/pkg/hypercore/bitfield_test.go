package hypercore

import (
	"testing"
)

func TestBitfieldBasicOperations(t *testing.T) {
	bf := NewBitfield()

	if bf.Get(0) || bf.Get(100) {
		t.Fatalf("expected all bits initially false")
	}

	if !bf.Set(5, true) {
		t.Fatalf("expected Set(5, true) to return true on change")
	}
	if !bf.Get(5) {
		t.Fatalf("expected Get(5) to return true")
	}
	if bf.Set(5, true) {
		t.Fatalf("expected Set(5, true) to return false when unchanged")
	}

	if !bf.Set(5, false) {
		t.Fatalf("expected Set(5, false) to return true on change")
	}
	if bf.Get(5) {
		t.Fatalf("expected Get(5) to return false")
	}
}

func TestBitfieldRangeAndContiguousLength(t *testing.T) {
	bf := NewBitfield()

	if bf.ContiguousLength() != 0 {
		t.Fatalf("expected contiguous length 0")
	}

	bf.SetRange(0, 10, true)
	if bf.ContiguousLength() != 10 {
		t.Fatalf("expected contiguous length 10, got %d", bf.ContiguousLength())
	}

	// Set bits across word boundary (e.g. 100 bits)
	bf.SetRange(10, 90, true)
	if bf.ContiguousLength() != 100 {
		t.Fatalf("expected contiguous length 100, got %d", bf.ContiguousLength())
	}

	// Create a gap at bit 50
	bf.Set(50, false)
	if bf.ContiguousLength() != 50 {
		t.Fatalf("expected contiguous length 50 after gap, got %d", bf.ContiguousLength())
	}
}

func TestRemoteBitfieldInsert(t *testing.T) {
	rbf := NewRemoteBitfield()
	rbf.Insert(0, []uint32{0b1111, 0b0011})

	if !rbf.Get(0) || !rbf.Get(1) || !rbf.Get(2) || !rbf.Get(3) {
		t.Fatalf("expected first 4 bits set in word 0")
	}
	if rbf.Get(4) {
		t.Fatalf("expected bit 4 to be false")
	}
	if !rbf.Get(32) || !rbf.Get(33) {
		t.Fatalf("expected bits 0 and 1 in word 1 to be set")
	}
}
