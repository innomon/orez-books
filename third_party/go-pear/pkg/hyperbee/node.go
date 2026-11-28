package hyperbee

import (
	"bytes"
	"errors"

	"google.golang.org/protobuf/encoding/protowire"

	"go-pear/pkg/compactenc"
)

var (
	ErrKeyNotFound    = errors.New("hyperbee: key not found")
	ErrInvalidNode    = errors.New("hyperbee: invalid b-tree node encoding")
	ErrDatabaseClosed = errors.New("hyperbee: database closed")
)

// KeyVal represents a single key-value entry stored in a Hyperbee B-Tree node.
type KeyVal struct {
	Seq   uint64
	Key   []byte
	Value []byte
}

// Entry is the external return type for Get/Iterator operations.
type Entry struct {
	Seq   uint64 `json:"seq"`
	Key   []byte `json:"key"`
	Value []byte `json:"value"`
}

// Node represents a B-Tree node in Hyperbee.
type Node struct {
	Seq      uint64
	Keys     []*KeyVal
	Children []uint64
}

// NewNode creates an empty B-Tree node.
func NewNode(seq uint64) *Node {
	return &Node{
		Seq:      seq,
		Keys:     make([]*KeyVal, 0),
		Children: make([]uint64, 0),
	}
}

// IsLeaf returns true if the node has no child pointers.
func (n *Node) IsLeaf() bool {
	return len(n.Children) == 0
}

// MarshalNode serializes a Node into standard Protobuf wire format.
// Schema:
//
//	message Key { uint64 seq = 1; bytes key = 2; bytes value = 3; }
//	message Node { repeated Key keys = 1; repeated uint64 children = 2 [packed=true]; uint64 seq = 3; }
func MarshalNode(n *Node) []byte {
	var buf []byte

	// 1. Repeated Keys
	for _, kv := range n.Keys {
		var keyBuf []byte
		if kv.Seq != 0 {
			keyBuf = protowire.AppendTag(keyBuf, 1, protowire.VarintType)
			keyBuf = protowire.AppendVarint(keyBuf, kv.Seq)
		}
		if len(kv.Key) > 0 {
			keyBuf = protowire.AppendTag(keyBuf, 2, protowire.BytesType)
			keyBuf = protowire.AppendBytes(keyBuf, kv.Key)
		}
		if kv.Value != nil {
			keyBuf = protowire.AppendTag(keyBuf, 3, protowire.BytesType)
			keyBuf = protowire.AppendBytes(keyBuf, kv.Value)
		}

		buf = protowire.AppendTag(buf, 1, protowire.BytesType)
		buf = protowire.AppendBytes(buf, keyBuf)
	}

	// 2. Repeated Children (packed)
	if len(n.Children) > 0 {
		var packed []byte
		for _, childSeq := range n.Children {
			packed = protowire.AppendVarint(packed, childSeq)
		}
		buf = protowire.AppendTag(buf, 2, protowire.BytesType)
		buf = protowire.AppendBytes(buf, packed)
	}

	// 3. Node Seq
	if n.Seq != 0 {
		buf = protowire.AppendTag(buf, 3, protowire.VarintType)
		buf = protowire.AppendVarint(buf, n.Seq)
	}

	return buf
}

// UnmarshalNode deserializes a Protobuf wire slice into a Node.
func UnmarshalNode(data []byte) (*Node, error) {
	node := &Node{
		Keys:     make([]*KeyVal, 0),
		Children: make([]uint64, 0),
	}

	for len(data) > 0 {
		num, typ, n := protowire.ConsumeTag(data)
		if n < 0 {
			return nil, ErrInvalidNode
		}
		data = data[n:]

		switch num {
		case 1:
			if typ != protowire.BytesType {
				return nil, ErrInvalidNode
			}
			keyMsg, n := protowire.ConsumeBytes(data)
			if n < 0 {
				return nil, ErrInvalidNode
			}
			data = data[n:]
			kv, err := unmarshalKeyVal(keyMsg)
			if err != nil {
				return nil, ErrInvalidNode
			}
			node.Keys = append(node.Keys, kv)

		case 2:
			if typ == protowire.BytesType { // Packed repeated varint
				packed, n := protowire.ConsumeBytes(data)
				if n < 0 {
					return nil, ErrInvalidNode
				}
				data = data[n:]
				for len(packed) > 0 {
					cSeq, cn := protowire.ConsumeVarint(packed)
					if cn < 0 {
						return nil, ErrInvalidNode
					}
					packed = packed[cn:]
					node.Children = append(node.Children, cSeq)
				}
			} else if typ == protowire.VarintType { // Unpacked repeated varint
				cSeq, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return nil, ErrInvalidNode
				}
				data = data[n:]
				node.Children = append(node.Children, cSeq)
			} else {
				return nil, ErrInvalidNode
			}

		case 3:
			if typ != protowire.VarintType {
				return nil, ErrInvalidNode
			}
			v, n := protowire.ConsumeVarint(data)
			if n < 0 {
				return nil, ErrInvalidNode
			}
			data = data[n:]
			node.Seq = v

		default:
			n := protowire.ConsumeFieldValue(num, typ, data)
			if n < 0 {
				return nil, ErrInvalidNode
			}
			data = data[n:]
		}
	}

	return node, nil
}

func unmarshalKeyVal(data []byte) (*KeyVal, error) {
	kv := &KeyVal{}
	var hasVal bool

	for len(data) > 0 {
		num, typ, n := protowire.ConsumeTag(data)
		if n < 0 {
			return nil, ErrInvalidNode
		}
		data = data[n:]

		switch num {
		case 1:
			if typ != protowire.VarintType {
				return nil, ErrInvalidNode
			}
			v, n := protowire.ConsumeVarint(data)
			if n < 0 {
				return nil, ErrInvalidNode
			}
			data = data[n:]
			kv.Seq = v

		case 2:
			if typ != protowire.BytesType {
				return nil, ErrInvalidNode
			}
			b, n := protowire.ConsumeBytes(data)
			if n < 0 {
				return nil, ErrInvalidNode
			}
			data = data[n:]
			kv.Key = b

		case 3:
			if typ != protowire.BytesType {
				return nil, ErrInvalidNode
			}
			b, n := protowire.ConsumeBytes(data)
			if n < 0 {
				return nil, ErrInvalidNode
			}
			data = data[n:]
			kv.Value = b
			hasVal = true

		default:
			n := protowire.ConsumeFieldValue(num, typ, data)
			if n < 0 {
				return nil, ErrInvalidNode
			}
			data = data[n:]
		}
	}

	if !hasVal {
		kv.Value = nil
	}

	return kv, nil
}

// PreencodeNode computes the buffer size required to serialize a Node.
func PreencodeNode(n *Node) int {
	return len(MarshalNode(n))
}

// EncodeNode serializes a Node into st.Buffer using Protobuf wire format.
func EncodeNode(st *compactenc.State, n *Node) {
	b := MarshalNode(n)
	st.Buffer = b
	st.Start = len(b)
	st.End = len(b)
}

// DecodeNode deserializes a binary slice into a Node using Protobuf wire format.
func DecodeNode(data []byte) (*Node, error) {
	return UnmarshalNode(data)
}

// FindKeyIndex performs binary search for a key in a sorted node's key list.
// Returns (index, exactMatch).
func (n *Node) FindKeyIndex(key []byte) (int, bool) {
	low, high := 0, len(n.Keys)-1
	for low <= high {
		mid := (low + high) / 2
		cmp := bytes.Compare(key, n.Keys[mid].Key)
		if cmp == 0 {
			return mid, true
		} else if cmp < 0 {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return low, false
}
