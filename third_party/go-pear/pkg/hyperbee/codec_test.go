package hyperbee

import (
	"bytes"
	"testing"
)

func TestHyperbeeProtobufHeaderCodec(t *testing.T) {
	hdr := &Header{
		Protocol: "hyperbee",
		Version:  1,
		Metadata: []byte("test"),
	}

	encoded := MarshalHeader(hdr)

	// Reference blob for Header:
	// Field 1 (string protocol = "hyperbee"): 0a 08 68 79 70 65 72 62 65 65
	// Field 2 (uint64 version = 1):           10 01
	// Field 3 (bytes metadata = "test"):      1a 04 74 65 73 74
	expected := []byte{
		0x0a, 0x08, 'h', 'y', 'p', 'e', 'r', 'b', 'e', 'e',
		0x10, 0x01,
		0x1a, 0x04, 't', 'e', 's', 't',
	}

	if !bytes.Equal(encoded, expected) {
		t.Fatalf("Header Marshal mismatch:\n got:  %x\n want: %x", encoded, expected)
	}

	decoded, err := UnmarshalHeader(encoded)
	if err != nil {
		t.Fatalf("UnmarshalHeader failed: %v", err)
	}
	if decoded.Protocol != hdr.Protocol || decoded.Version != hdr.Version || !bytes.Equal(decoded.Metadata, hdr.Metadata) {
		t.Fatalf("Header decoded mismatch: %+v vs %+v", decoded, hdr)
	}
}

func TestHyperbeeProtobufNodeCodec(t *testing.T) {
	node := &Node{
		Seq: 1,
		Keys: []*KeyVal{
			{
				Seq:   10,
				Key:   []byte("foo"),
				Value: []byte("bar"),
			},
		},
		Children: []uint64{2, 3},
	}

	encoded := MarshalNode(node)

	// Reference blob for Node:
	// Field 1 (Key):
	//   Key.Seq (10):    08 0a
	//   Key.Key ("foo"): 12 03 66 6f 6f
	//   Key.Val ("bar"): 1a 03 62 61 72
	//   Key submessage len = 12 (0x0c) -> 0a 0c ...
	// Field 2 (Children [2, 3] packed): 12 02 02 03
	// Field 3 (Seq 1):                  18 01
	expected := []byte{
		0x0a, 0x0c, 0x08, 0x0a, 0x12, 0x03, 'f', 'o', 'o', 0x1a, 0x03, 'b', 'a', 'r',
		0x12, 0x02, 0x02, 0x03,
		0x18, 0x01,
	}

	if !bytes.Equal(encoded, expected) {
		t.Fatalf("Node Marshal mismatch:\n got:  %x\n want: %x", encoded, expected)
	}

	decoded, err := UnmarshalNode(encoded)
	if err != nil {
		t.Fatalf("UnmarshalNode failed: %v", err)
	}
	if decoded.Seq != node.Seq || len(decoded.Keys) != 1 || len(decoded.Children) != 2 {
		t.Fatalf("Node decoded structure mismatch: %+v", decoded)
	}
	if decoded.Keys[0].Seq != 10 || string(decoded.Keys[0].Key) != "foo" || string(decoded.Keys[0].Value) != "bar" {
		t.Fatalf("Node decoded key mismatch: %+v", decoded.Keys[0])
	}
	if decoded.Children[0] != 2 || decoded.Children[1] != 3 {
		t.Fatalf("Node decoded children mismatch: %+v", decoded.Children)
	}
}

func TestHyperbeeProtobufNodeTombstone(t *testing.T) {
	// Tombstone (deleted key, value == nil)
	node := &Node{
		Seq: 5,
		Keys: []*KeyVal{
			{
				Seq:   12,
				Key:   []byte("deleted"),
				Value: nil,
			},
		},
	}

	encoded := MarshalNode(node)

	decoded, err := UnmarshalNode(encoded)
	if err != nil {
		t.Fatalf("UnmarshalNode failed: %v", err)
	}
	if len(decoded.Keys) != 1 {
		t.Fatalf("expected 1 key, got %d", len(decoded.Keys))
	}
	if decoded.Keys[0].Value != nil {
		t.Fatalf("expected tombstone (nil value), got %v", decoded.Keys[0].Value)
	}
}
