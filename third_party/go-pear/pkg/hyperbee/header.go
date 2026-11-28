package hyperbee

import (
	"errors"

	"google.golang.org/protobuf/encoding/protowire"

	"go-pear/pkg/compactenc"
)

const (
	// HeaderProtocolID is the standard protocol identifier for Hyperbee block 0.
	HeaderProtocolID = "hyperbee"
	// HeaderVersion is the default Hyperbee header format version.
	HeaderVersion uint64 = 1
)

var (
	ErrInvalidHeader = errors.New("hyperbee: invalid header block 0")
)

// Header represents the metadata header stored at Block 0 of a Hyperbee Hypercore.
type Header struct {
	Protocol string
	Version  uint64
	Metadata []byte
}

// MarshalHeader serializes a Header into standard Protobuf wire format.
func MarshalHeader(h *Header) []byte {
	var buf []byte
	if h.Protocol != "" {
		buf = protowire.AppendTag(buf, 1, protowire.BytesType)
		buf = protowire.AppendString(buf, h.Protocol)
	}
	if h.Version != 0 {
		buf = protowire.AppendTag(buf, 2, protowire.VarintType)
		buf = protowire.AppendVarint(buf, h.Version)
	}
	if len(h.Metadata) > 0 {
		buf = protowire.AppendTag(buf, 3, protowire.BytesType)
		buf = protowire.AppendBytes(buf, h.Metadata)
	}
	return buf
}

// UnmarshalHeader deserializes a Protobuf wire slice into a Header.
func UnmarshalHeader(data []byte) (*Header, error) {
	h := &Header{}
	for len(data) > 0 {
		num, typ, n := protowire.ConsumeTag(data)
		if n < 0 {
			return nil, ErrInvalidHeader
		}
		data = data[n:]
		switch num {
		case 1:
			if typ != protowire.BytesType {
				return nil, ErrInvalidHeader
			}
			s, n := protowire.ConsumeString(data)
			if n < 0 {
				return nil, ErrInvalidHeader
			}
			data = data[n:]
			h.Protocol = s
		case 2:
			if typ != protowire.VarintType {
				return nil, ErrInvalidHeader
			}
			v, n := protowire.ConsumeVarint(data)
			if n < 0 {
				return nil, ErrInvalidHeader
			}
			data = data[n:]
			h.Version = v
		case 3:
			if typ != protowire.BytesType {
				return nil, ErrInvalidHeader
			}
			b, n := protowire.ConsumeBytes(data)
			if n < 0 {
				return nil, ErrInvalidHeader
			}
			data = data[n:]
			h.Metadata = b
		default:
			n := protowire.ConsumeFieldValue(num, typ, data)
			if n < 0 {
				return nil, ErrInvalidHeader
			}
			data = data[n:]
		}
	}

	if h.Protocol != HeaderProtocolID {
		return nil, ErrInvalidHeader
	}

	return h, nil
}

// PreencodeHeader calculates the byte size needed to serialize a Header.
func PreencodeHeader(h *Header) int {
	return len(MarshalHeader(h))
}

// EncodeHeader serializes a Header into st.Buffer using Protobuf wire format.
func EncodeHeader(st *compactenc.State, h *Header) {
	b := MarshalHeader(h)
	st.Buffer = b
	st.Start = len(b)
	st.End = len(b)
}

// DecodeHeader deserializes a binary slice into a Header using Protobuf wire format.
func DecodeHeader(data []byte) (*Header, error) {
	return UnmarshalHeader(data)
}
