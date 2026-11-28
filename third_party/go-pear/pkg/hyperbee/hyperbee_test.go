package hyperbee

import (
	"bytes"
	"fmt"
	"testing"

	"go-pear/pkg/compactenc"
	"go-pear/pkg/hypercore"
)

func TestHyperbeeNodeEncodingAndDecoding(t *testing.T) {
	node := &Node{
		Seq: 10,
		Keys: []*KeyVal{
			{Seq: 10, Key: []byte("alpha"), Value: []byte("val-alpha")},
			{Seq: 11, Key: []byte("beta"), Value: nil}, // Tombstone
			{Seq: 12, Key: []byte("gamma"), Value: []byte("val-gamma")},
		},
		Children: []uint64{2, 5, 8, 9},
	}

	sz := PreencodeNode(node)
	st := compactenc.NewAllocatedState(sz)
	EncodeNode(st, node)

	decoded, err := DecodeNode(st.Buffer)
	if err != nil {
		t.Fatalf("DecodeNode failed: %v", err)
	}

	if decoded.Seq != node.Seq {
		t.Errorf("Seq mismatch: %d vs %d", decoded.Seq, node.Seq)
	}
	if len(decoded.Keys) != len(node.Keys) {
		t.Fatalf("Keys count mismatch: %d vs %d", len(decoded.Keys), len(node.Keys))
	}
	for i, kv := range decoded.Keys {
		if !bytes.Equal(kv.Key, node.Keys[i].Key) {
			t.Errorf("key[%d] mismatch: %s vs %s", i, kv.Key, node.Keys[i].Key)
		}
		if !bytes.Equal(kv.Value, node.Keys[i].Value) {
			t.Errorf("val[%d] mismatch: %s vs %s", i, kv.Value, node.Keys[i].Value)
		}
	}
	if len(decoded.Children) != len(node.Children) {
		t.Fatalf("Children count mismatch: %d vs %d", len(decoded.Children), len(node.Children))
	}
	for i, c := range decoded.Children {
		if c != node.Children[i] {
			t.Errorf("child[%d] mismatch: %d vs %d", i, c, node.Children[i])
		}
	}
}

func TestHyperbeeBasicOperationsAndSplits(t *testing.T) {
	core := hypercore.New(nil, nil)
	hb, err := New(core, Options{MaxKeys: 4})
	if err != nil {
		t.Fatalf("New Hyperbee failed: %v", err)
	}

	// Insert 20 keys (forcing multiple splits)
	for i := 0; i < 20; i++ {
		key := []byte(fmt.Sprintf("key-%03d", i))
		val := []byte(fmt.Sprintf("val-%03d", i))
		entry, err := hb.Put(key, val)
		if err != nil {
			t.Fatalf("Put(%s) failed: %v", key, err)
		}
		if !bytes.Equal(entry.Key, key) || !bytes.Equal(entry.Value, val) {
			t.Errorf("Put returned unexpected entry: %s=%s", entry.Key, entry.Value)
		}
	}

	// Verify all keys can be fetched
	for i := 0; i < 20; i++ {
		key := []byte(fmt.Sprintf("key-%03d", i))
		expectedVal := []byte(fmt.Sprintf("val-%03d", i))
		entry, err := hb.Get(key)
		if err != nil {
			t.Fatalf("Get(%s) failed: %v", key, err)
		}
		if !bytes.Equal(entry.Value, expectedVal) {
			t.Errorf("Get(%s) value mismatch: %s vs %s", key, entry.Value, expectedVal)
		}
	}

	// Test non-existent key
	_, err = hb.Get([]byte("missing-key"))
	if err != ErrKeyNotFound {
		t.Errorf("expected ErrKeyNotFound, got %v", err)
	}

	// Test update existing key
	_, err = hb.Put([]byte("key-005"), []byte("updated-val-005"))
	if err != nil {
		t.Fatalf("Put update failed: %v", err)
	}
	entry, err := hb.Get([]byte("key-005"))
	if err != nil || !bytes.Equal(entry.Value, []byte("updated-val-005")) {
		t.Errorf("Get updated key-005 failed: %v, val: %s", err, entry.Value)
	}

	// Test deletion (tombstone)
	_, err = hb.Del([]byte("key-010"))
	if err != nil {
		t.Fatalf("Del key-010 failed: %v", err)
	}
	_, err = hb.Get([]byte("key-010"))
	if err != ErrKeyNotFound {
		t.Errorf("expected ErrKeyNotFound after Del, got %v", err)
	}
}

func TestHyperbeeBatchAndNamespaces(t *testing.T) {
	core := hypercore.New(nil, nil)
	hb, err := New(core)
	if err != nil {
		t.Fatalf("New Hyperbee failed: %v", err)
	}

	// Batch write
	batch := hb.Batch()
	_ = batch.Put([]byte("batch-1"), []byte("data-1"))
	_ = batch.Put([]byte("batch-2"), []byte("data-2"))
	_ = batch.Put([]byte("batch-3"), []byte("data-3"))
	if err := batch.Flush(); err != nil {
		t.Fatalf("Batch Flush failed: %v", err)
	}

	for _, k := range []string{"batch-1", "batch-2", "batch-3"} {
		entry, err := hb.Get([]byte(k))
		if err != nil || entry == nil {
			t.Errorf("Get(%s) failed after batch: %v", k, err)
		}
	}

	// Test Sub namespace
	userSub := hb.Sub("users/")
	_, _ = userSub.Put([]byte("alice"), []byte(`{"role":"admin"}`))
	_, _ = userSub.Put([]byte("bob"), []byte(`{"role":"guest"}`))

	aliceEntry, err := userSub.Get([]byte("alice"))
	if err != nil || !bytes.Contains(aliceEntry.Value, []byte("admin")) {
		t.Errorf("userSub.Get(alice) failed: %v", err)
	}

	// Direct get on root with prefix
	rootAlice, err := hb.Get([]byte("users/alice"))
	if err != nil || !bytes.Equal(rootAlice.Value, aliceEntry.Value) {
		t.Errorf("hb.Get(users/alice) failed: %v", err)
	}
}

func TestHyperbeeRangeIteratorAndSnapshots(t *testing.T) {
	core := hypercore.New(nil, nil)
	hb, _ := New(core, Options{MaxKeys: 4})

	for i := 0; i < 10; i++ {
		_, _ = hb.Put([]byte(fmt.Sprintf("item-%02d", i)), []byte(fmt.Sprintf("%d", i)))
	}

	ver10 := hb.Version()

	// Append more
	for i := 10; i < 20; i++ {
		_, _ = hb.Put([]byte(fmt.Sprintf("item-%02d", i)), []byte(fmt.Sprintf("%d", i)))
	}

	// Test Range Iterator with GTE and LTE
	it := hb.CreateReadStream(RangeOptions{
		GTE:   []byte("item-03"),
		LTE:   []byte("item-07"),
		Limit: 10,
	})

	var found []string
	for it.HasNext() {
		e := it.Next()
		found = append(found, string(e.Key))
	}

	expected := []string{"item-03", "item-04", "item-05", "item-06", "item-07"}
	if len(found) != len(expected) {
		t.Fatalf("Iterator count mismatch: %v vs %v", found, expected)
	}
	for i, exp := range expected {
		if found[i] != exp {
			t.Errorf("iterator[%d] = %s, expected %s", i, found[i], exp)
		}
	}

	// Test Reverse Iterator
	itRev := hb.CreateReadStream(RangeOptions{
		GTE:     []byte("item-03"),
		LTE:     []byte("item-05"),
		Reverse: true,
	})
	var revFound []string
	for itRev.HasNext() {
		revFound = append(revFound, string(itRev.Next().Key))
	}
	expectedRev := []string{"item-05", "item-04", "item-03"}
	if len(revFound) != len(expectedRev) {
		t.Fatalf("Reverse iterator mismatch: %v vs %v", revFound, expectedRev)
	}

	// Test Historic Checkout
	historic, err := hb.Checkout(ver10)
	if err != nil {
		t.Fatalf("Checkout failed: %v", err)
	}
	// Key 05 should exist
	if _, err := historic.Get([]byte("item-05")); err != nil {
		t.Errorf("historic get item-05 failed: %v", err)
	}
	// Key 15 should NOT exist in historic snapshot
	if _, err := historic.Get([]byte("item-15")); err != ErrKeyNotFound {
		t.Errorf("expected item-15 to not exist in historic snapshot, got: %v", err)
	}
}

func TestHyperbeeHeaderBlock0AndCAS(t *testing.T) {
	core := hypercore.New(nil, nil)
	hb, err := New(core)
	if err != nil {
		t.Fatalf("New Hyperbee failed: %v", err)
	}

	// 1. Initial write creates Header at Block 0
	_, err = hb.Put([]byte("hero"), []byte("Antigravity"))
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	hdr, err := hb.GetHeader()
	if err != nil {
		t.Fatalf("GetHeader failed: %v", err)
	}
	if hdr.Protocol != "hyperbee" || hdr.Version != 1 {
		t.Errorf("unexpected header: %+v", hdr)
	}

	// 2. Test Compare-And-Swap (CAS)
	// Update with matching CAS
	_, err = hb.PutCAS([]byte("hero"), []byte("Hypercore"), func(prev, next *Entry) bool {
		return prev != nil && string(prev.Value) == "Antigravity"
	})
	if err != nil {
		t.Fatalf("PutCAS matching failed: %v", err)
	}

	entry, _ := hb.Get([]byte("hero"))
	if string(entry.Value) != "Hypercore" {
		t.Errorf("expected updated value 'Hypercore', got %s", string(entry.Value))
	}

	// Abort with non-matching CAS
	aborted, err := hb.PutCAS([]byte("hero"), []byte("Failed"), func(prev, next *Entry) bool {
		return prev != nil && string(prev.Value) == "WrongValue"
	})
	if err != nil || aborted != nil {
		t.Errorf("expected aborted CAS write, got entry=%v, err=%v", aborted, err)
	}

	entry2, _ := hb.Get([]byte("hero"))
	if string(entry2.Value) != "Hypercore" {
		t.Errorf("value changed despite failing CAS: %s", string(entry2.Value))
	}
}

func TestHyperbeeDiffAndHistoryStreams(t *testing.T) {
	core := hypercore.New(nil, nil)
	hb, _ := New(core)

	_, _ = hb.Put([]byte("doc/1"), []byte("Initial v1"))
	_, _ = hb.Put([]byte("doc/2"), []byte("Intro v1"))

	v1Snap, _ := hb.Snapshot()

	_, _ = hb.Put([]byte("doc/1"), []byte("Updated v2"))
	_, _ = hb.Put([]byte("doc/3"), []byte("Chapter 1"))

	v2Snap, _ := hb.Snapshot()

	// 1. Test Diff Stream between v1 and v2
	diffIt := v1Snap.CreateDiffStream(v2Snap)
	diffCount := 0
	for diffIt.HasNext() {
		d := diffIt.Next()
		diffCount++
		if d.Left != nil && d.Right != nil {
			// doc/1 modified
			if string(d.Left.Value) != "Initial v1" || string(d.Right.Value) != "Updated v2" {
				t.Errorf("unexpected modified diff: %+v", d)
			}
		}
	}
	if diffCount < 2 {
		t.Errorf("expected at least 2 diffs (1 mod, 1 add), got %d", diffCount)
	}

	// 2. Test History Stream
	histIt := hb.CreateHistoryStream()
	histCount := 0
	for histIt.HasNext() {
		h := histIt.Next()
		histCount++
		if len(h.Entry.Key) == 0 {
			t.Errorf("invalid history entry: %+v", h)
		}
	}
	if histCount != 4 {
		t.Errorf("expected 4 history mutation steps, got %d", histCount)
	}
}
