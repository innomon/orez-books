package compactenc

import (
	"bytes"
	"math"
	"testing"
)

func TestUintEncoding(t *testing.T) {
	testCases := []struct {
		val          uint64
		expectedSize int
	}{
		{0, 1},
		{1, 1},
		{252, 1},
		{253, 3},
		{65535, 3},
		{65536, 5},
		{4294967295, 5},
		{4294967296, 9},
		{math.MaxUint64, 9},
	}

	for _, tc := range testCases {
		size := PreencodeUint(tc.val)
		if size != tc.expectedSize {
			t.Errorf("PreencodeUint(%d): expected %d, got %d", tc.val, tc.expectedSize, size)
		}

		s := NewAllocatedState(size)
		if err := EncodeUint(s, tc.val); err != nil {
			t.Fatalf("EncodeUint(%d) failed: %v", tc.val, err)
		}
		if s.Start != tc.expectedSize {
			t.Errorf("expected s.Start=%d, got %d", tc.expectedSize, s.Start)
		}

		decodeState := NewState(s.Bytes())
		decoded, err := DecodeUint(decodeState)
		if err != nil {
			t.Fatalf("DecodeUint(%d) failed: %v", tc.val, err)
		}
		if decoded != tc.val {
			t.Errorf("expected %d, got %d", tc.val, decoded)
		}
	}
}

func TestIntEncoding(t *testing.T) {
	testCases := []int64{
		0,
		1,
		-1,
		2,
		-2,
		127,
		-128,
		32767,
		-32768,
		2147483647,
		-2147483648,
		math.MaxInt64,
		math.MinInt64,
		math.MinInt64 + 1,
		-1,
		0,
	}

	for _, val := range testCases {
		size := PreencodeInt(val)
		s := NewAllocatedState(size)
		if err := EncodeInt(s, val); err != nil {
			t.Fatalf("EncodeInt(%d) failed: %v", val, err)
		}

		decodeState := NewState(s.Bytes())
		decoded, err := DecodeInt(decodeState)
		if err != nil {
			t.Fatalf("DecodeInt(%d) failed: %v", val, err)
		}
		if decoded != val {
			t.Errorf("expected %d, got %d", val, decoded)
		}
	}
}

func TestBufferAndStringEncoding(t *testing.T) {
	// String tests
	stringsToTest := []string{
		"",
		"hello world",
		"pear://abcdef1234567890",
		"🚀 Peer-to-peer 🍐 decentralized runtime",
		string(make([]byte, 1000)),
	}

	for _, str := range stringsToTest {
		size := PreencodeString(str)
		s := NewAllocatedState(size)
		if err := EncodeString(s, str); err != nil {
			t.Fatalf("EncodeString(%q) failed: %v", str, err)
		}

		decodeState := NewState(s.Bytes())
		decoded, err := DecodeString(decodeState)
		if err != nil {
			t.Fatalf("DecodeString(%q) failed: %v", str, err)
		}
		if decoded != str {
			t.Errorf("expected string %q, got %q", str, decoded)
		}
	}

	// Raw buffer tests
	rawBuf := []byte{0x01, 0x02, 0x03, 0x04, 0xff, 0xfe, 0xfd}
	size := PreencodeBuffer(rawBuf)
	s := NewAllocatedState(size)
	if err := EncodeBuffer(s, rawBuf); err != nil {
		t.Fatalf("EncodeBuffer failed: %v", err)
	}

	decodeState := NewState(s.Bytes())
	decoded, err := DecodeBuffer(decodeState)
	if err != nil {
		t.Fatalf("DecodeBuffer failed: %v", err)
	}
	if !bytes.Equal(decoded, rawBuf) {
		t.Errorf("expected %x, got %x", rawBuf, decoded)
	}
}

func TestFixedCodecs(t *testing.T) {
	// Fixed32
	var f32 [32]byte
	for i := range f32 {
		f32[i] = byte(i)
	}
	s := NewAllocatedState(32)
	if err := EncodeFixed32(s, f32); err != nil {
		t.Fatalf("EncodeFixed32 failed: %v", err)
	}
	decodeState := NewState(s.Bytes())
	dec32, err := DecodeFixed32(decodeState)
	if err != nil {
		t.Fatalf("DecodeFixed32 failed: %v", err)
	}
	if dec32 != f32 {
		t.Errorf("expected %v, got %v", f32, dec32)
	}

	// Fixed64
	var f64 [64]byte
	for i := range f64 {
		f64[i] = byte(i * 2)
	}
	s64 := NewAllocatedState(64)
	if err := EncodeFixed64(s64, f64); err != nil {
		t.Fatalf("EncodeFixed64 failed: %v", err)
	}
	decodeState64 := NewState(s64.Bytes())
	dec64, err := DecodeFixed64(decodeState64)
	if err != nil {
		t.Fatalf("DecodeFixed64 failed: %v", err)
	}
	if dec64 != f64 {
		t.Errorf("expected %v, got %v", f64, dec64)
	}
}

func TestErrorsAndBounds(t *testing.T) {
	// Buffer too small for EncodeUint
	sSmall := NewAllocatedState(0)
	if err := EncodeUint(sSmall, 10); err != ErrBufferTooSmall {
		t.Errorf("expected ErrBufferTooSmall, got %v", err)
	}

	// Premature EOF for DecodeUint
	sEmpty := NewState([]byte{})
	if _, err := DecodeUint(sEmpty); err != ErrUnexpectedEOF {
		t.Errorf("expected ErrUnexpectedEOF, got %v", err)
	}

	// Truncated multi-byte tag
	sTruncated := NewState([]byte{0xfd, 0x01})
	if _, err := DecodeUint(sTruncated); err != ErrUnexpectedEOF {
		t.Errorf("expected ErrUnexpectedEOF on truncated 16-bit uint, got %v", err)
	}

	// State helper methods
	s := NewAllocatedState(10)
	s.EnsureCapacity(50)
	if len(s.Buffer) < 50 {
		t.Errorf("expected capacity >= 50, got %d", len(s.Buffer))
	}
	if s.Remaining() != len(s.Buffer) {
		t.Errorf("expected remaining %d, got %d", len(s.Buffer), s.Remaining())
	}
	s.Reset()
	if s.Start != 0 {
		t.Errorf("expected reset start=0, got %d", s.Start)
	}
}

func TestFixedUint64(t *testing.T) {
	testVals := []uint64{0, 1, 0x123456789abcdef0, math.MaxUint64}
	for _, val := range testVals {
		sz := PreencodeUint64(val)
		if sz != 8 {
			t.Fatalf("expected 8, got %d", sz)
		}
		s := NewAllocatedState(sz)
		if err := EncodeUint64(s, val); err != nil {
			t.Fatalf("EncodeUint64 failed: %v", err)
		}
		decState := NewState(s.Bytes())
		dec, err := DecodeUint64(decState)
		if err != nil {
			t.Fatalf("DecodeUint64 failed: %v", err)
		}
		if dec != val {
			t.Errorf("expected %d, got %d", val, dec)
		}
	}
}

func TestUint32Array(t *testing.T) {
	arr := []uint32{1, 2, 4294967295, 0, 123456}
	sz := PreencodeUint32Array(arr)
	s := NewAllocatedState(sz)
	if err := EncodeUint32Array(s, arr); err != nil {
		t.Fatalf("EncodeUint32Array failed: %v", err)
	}
	decState := NewState(s.Bytes())
	dec, err := DecodeUint32Array(decState)
	if err != nil {
		t.Fatalf("DecodeUint32Array failed: %v", err)
	}
	if len(dec) != len(arr) {
		t.Fatalf("expected len %d, got %d", len(arr), len(dec))
	}
	for i := range arr {
		if dec[i] != arr[i] {
			t.Errorf("at index %d: expected %d, got %d", i, arr[i], dec[i])
		}
	}
}

func TestFixed32Array(t *testing.T) {
	arr := [][32]byte{
		{1, 2, 3},
		{4, 5, 6},
	}
	sz := PreencodeFixed32Array(arr)
	s := NewAllocatedState(sz)
	if err := EncodeFixed32Array(s, arr); err != nil {
		t.Fatalf("EncodeFixed32Array failed: %v", err)
	}
	decState := NewState(s.Bytes())
	dec, err := DecodeFixed32Array(decState)
	if err != nil {
		t.Fatalf("DecodeFixed32Array failed: %v", err)
	}
	if len(dec) != len(arr) {
		t.Fatalf("expected len %d, got %d", len(arr), len(dec))
	}
	for i := range arr {
		if dec[i] != arr[i] {
			t.Errorf("at index %d: expected %v, got %v", i, arr[i], dec[i])
		}
	}
}

func TestOptionalBuffer(t *testing.T) {
	// Nil buffer
	szNil := PreencodeOptionalBuffer(nil)
	sNil := NewAllocatedState(szNil)
	if err := EncodeOptionalBuffer(sNil, nil); err != nil {
		t.Fatalf("EncodeOptionalBuffer nil failed: %v", err)
	}
	decNilState := NewState(sNil.Bytes())
	decNil, err := DecodeOptionalBuffer(decNilState)
	if err != nil {
		t.Fatalf("DecodeOptionalBuffer nil failed: %v", err)
	}
	if decNil != nil {
		t.Errorf("expected nil, got %v", decNil)
	}

	// Non-nil buffer
	val := []byte("hello optional buffer")
	szVal := PreencodeOptionalBuffer(val)
	sVal := NewAllocatedState(szVal)
	if err := EncodeOptionalBuffer(sVal, val); err != nil {
		t.Fatalf("EncodeOptionalBuffer val failed: %v", err)
	}
	decValState := NewState(sVal.Bytes())
	decVal, err := DecodeOptionalBuffer(decValState)
	if err != nil {
		t.Fatalf("DecodeOptionalBuffer val failed: %v", err)
	}
	if !bytes.Equal(decVal, val) {
		t.Errorf("expected %s, got %s", val, decVal)
	}
}
