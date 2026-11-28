package hyperdrive

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"sync"

	"go-pear/pkg/compactenc"
	"go-pear/pkg/hypercore"
)

var (
	// ErrInvalidBlobDescriptor is returned when a blob descriptor is malformed or out of bounds.
	ErrInvalidBlobDescriptor = errors.New("hyperdrive: invalid blob descriptor")
)

// DefaultBlockSize is the default chunk size (64KB) for blob partitioning.
const DefaultBlockSize = 64 * 1024

// BlobDescriptor defines the physical storage location of a blob within a content Hypercore.
type BlobDescriptor struct {
	BlockOffset uint64 `json:"block_offset"`
	BlockLength uint64 `json:"block_length"`
	ByteOffset  uint64 `json:"byte_offset"`
	ByteLength  uint64 `json:"byte_length"`
}

// PreencodeBlobDescriptor calculates the required compact-encoding buffer size for a BlobDescriptor.
func PreencodeBlobDescriptor(d *BlobDescriptor) int {
	if d == nil {
		return compactenc.PreencodeUint(0) * 4
	}
	return compactenc.PreencodeUint(d.BlockOffset) +
		compactenc.PreencodeUint(d.BlockLength) +
		compactenc.PreencodeUint(d.ByteOffset) +
		compactenc.PreencodeUint(d.ByteLength)
}

// EncodeBlobDescriptor serializes a BlobDescriptor into compact-encoding state.
func EncodeBlobDescriptor(state *compactenc.State, d *BlobDescriptor) error {
	if d == nil {
		d = &BlobDescriptor{}
	}
	if err := compactenc.EncodeUint(state, d.BlockOffset); err != nil {
		return err
	}
	if err := compactenc.EncodeUint(state, d.BlockLength); err != nil {
		return err
	}
	if err := compactenc.EncodeUint(state, d.ByteOffset); err != nil {
		return err
	}
	return compactenc.EncodeUint(state, d.ByteLength)
}

// DecodeBlobDescriptor deserializes a BlobDescriptor from compact-encoding state.
func DecodeBlobDescriptor(state *compactenc.State) (*BlobDescriptor, error) {
	blockOffset, err := compactenc.DecodeUint(state)
	if err != nil {
		return nil, fmt.Errorf("failed to decode block offset: %w", err)
	}
	blockLength, err := compactenc.DecodeUint(state)
	if err != nil {
		return nil, fmt.Errorf("failed to decode block length: %w", err)
	}
	byteOffset, err := compactenc.DecodeUint(state)
	if err != nil {
		return nil, fmt.Errorf("failed to decode byte offset: %w", err)
	}
	byteLength, err := compactenc.DecodeUint(state)
	if err != nil {
		return nil, fmt.Errorf("failed to decode byte length: %w", err)
	}

	return &BlobDescriptor{
		BlockOffset: blockOffset,
		BlockLength: blockLength,
		ByteOffset:  byteOffset,
		ByteLength:  byteLength,
	}, nil
}

// Hyperblobs manages chunked blob storage over an underlying Hypercore.
type Hyperblobs struct {
	mu        sync.RWMutex
	core      *hypercore.Hypercore
	blockSize int
}

// NewHyperblobs creates a Hyperblobs instance wrapping a Hypercore with a given chunk size.
func NewHyperblobs(core *hypercore.Hypercore, blockSize int) *Hyperblobs {
	if blockSize <= 0 {
		blockSize = DefaultBlockSize
	}
	return &Hyperblobs{
		core:      core,
		blockSize: blockSize,
	}
}

// Core returns the underlying content Hypercore.
func (h *Hyperblobs) Core() *hypercore.Hypercore {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.core
}

// BlockSize returns the configured chunk block size.
func (h *Hyperblobs) BlockSize() int {
	return h.blockSize
}

// Put writes an arbitrary byte slice into the content Hypercore and returns its BlobDescriptor.
func (h *Hyperblobs) Put(data []byte) (*BlobDescriptor, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	dataLen := uint64(len(data))
	startBlock := h.core.Length()

	if dataLen == 0 {
		// Empty payload takes 1 zero-length block
		if _, err := h.core.Append([]byte{}); err != nil {
			return nil, fmt.Errorf("failed to append empty blob block: %w", err)
		}
		return &BlobDescriptor{
			BlockOffset: startBlock,
			BlockLength: 1,
			ByteOffset:  0,
			ByteLength:  0,
		}, nil
	}

	var blockCount uint64
	for offset := 0; offset < len(data); offset += h.blockSize {
		end := offset + h.blockSize
		if end > len(data) {
			end = len(data)
		}
		chunk := data[offset:end]
		if _, err := h.core.Append(chunk); err != nil {
			return nil, fmt.Errorf("failed to append blob chunk: %w", err)
		}
		blockCount++
	}

	return &BlobDescriptor{
		BlockOffset: startBlock,
		BlockLength: blockCount,
		ByteOffset:  0,
		ByteLength:  dataLen,
	}, nil
}

// Get retrieves the full byte slice referenced by the BlobDescriptor.
func (h *Hyperblobs) Get(desc *BlobDescriptor) ([]byte, error) {
	if desc == nil {
		return nil, ErrInvalidBlobDescriptor
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	if desc.ByteLength == 0 {
		return []byte{}, nil
	}

	totalRead := uint64(0)
	buf := make([]byte, 0, desc.ByteLength)

	for b := uint64(0); b < desc.BlockLength; b++ {
		blockIdx := desc.BlockOffset + b
		chunk, err := h.core.Get(blockIdx)
		if err != nil {
			return nil, fmt.Errorf("failed to get block %d: %w", blockIdx, err)
		}

		if b == 0 && desc.ByteOffset > 0 {
			if desc.ByteOffset >= uint64(len(chunk)) {
				return nil, fmt.Errorf("byte offset %d out of bounds for first block len %d", desc.ByteOffset, len(chunk))
			}
			chunk = chunk[desc.ByteOffset:]
		}

		needed := desc.ByteLength - totalRead
		if uint64(len(chunk)) > needed {
			chunk = chunk[:needed]
		}

		buf = append(buf, chunk...)
		totalRead += uint64(len(chunk))

		if totalRead >= desc.ByteLength {
			break
		}
	}

	if uint64(len(buf)) != desc.ByteLength {
		return nil, fmt.Errorf("retrieved blob length mismatch: expected %d, got %d", desc.ByteLength, len(buf))
	}

	return buf, nil
}

// BlobReadStream implements io.ReadCloser over a BlobDescriptor.
type BlobReadStream struct {
	blobs      *Hyperblobs
	desc       *BlobDescriptor
	currentBlk uint64
	currentBuf *bytes.Reader
	bytesRead  uint64
	closed     bool
	mu         sync.Mutex
}

// CreateReadStream returns an io.ReadCloser for streaming blob data.
func (h *Hyperblobs) CreateReadStream(desc *BlobDescriptor) *BlobReadStream {
	return &BlobReadStream{
		blobs:      h,
		desc:       desc,
		currentBlk: 0,
	}
}

func (s *BlobReadStream) Read(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return 0, io.ErrClosedPipe
	}
	if s.desc == nil || s.bytesRead >= s.desc.ByteLength {
		return 0, io.EOF
	}

	for {
		if s.currentBuf != nil && s.currentBuf.Len() > 0 {
			n, err := s.currentBuf.Read(p)
			s.bytesRead += uint64(n)
			if s.bytesRead >= s.desc.ByteLength {
				return n, io.EOF
			}
			return n, err
		}

		if s.currentBlk >= s.desc.BlockLength {
			return 0, io.EOF
		}

		blockIdx := s.desc.BlockOffset + s.currentBlk
		chunk, err := s.blobs.core.Get(blockIdx)
		if err != nil {
			return 0, fmt.Errorf("failed to read block %d in stream: %w", blockIdx, err)
		}

		if s.currentBlk == 0 && s.desc.ByteOffset > 0 {
			if s.desc.ByteOffset < uint64(len(chunk)) {
				chunk = chunk[s.desc.ByteOffset:]
			} else {
				chunk = nil
			}
		}

		remaining := s.desc.ByteLength - s.bytesRead
		if uint64(len(chunk)) > remaining {
			chunk = chunk[:remaining]
		}

		s.currentBlk++
		s.currentBuf = bytes.NewReader(chunk)
	}
}

// Close closes the stream.
func (s *BlobReadStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.currentBuf = nil
	return nil
}

// BlobWriteStream implements io.WriteCloser for writing streaming payloads into Hyperblobs.
type BlobWriteStream struct {
	blobs      *Hyperblobs
	buffer     []byte
	startBlock uint64
	blockCount uint64
	totalBytes uint64
	desc       *BlobDescriptor
	closed     bool
	mu         sync.Mutex
}

// CreateWriteStream creates a streaming writer that chunks incoming data into blocks.
func (h *Hyperblobs) CreateWriteStream() *BlobWriteStream {
	return &BlobWriteStream{
		blobs:      h,
		buffer:     make([]byte, 0, h.blockSize),
		startBlock: h.core.Length(),
	}
}

func (w *BlobWriteStream) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return 0, io.ErrClosedPipe
	}

	total := len(p)
	w.totalBytes += uint64(total)

	for len(p) > 0 {
		space := w.blobs.blockSize - len(w.buffer)
		if space <= 0 {
			if _, err := w.blobs.core.Append(w.buffer); err != nil {
				return 0, fmt.Errorf("failed to flush blob chunk: %w", err)
			}
			w.blockCount++
			w.buffer = w.buffer[:0]
			space = w.blobs.blockSize
		}

		toCopy := len(p)
		if toCopy > space {
			toCopy = space
		}

		w.buffer = append(w.buffer, p[:toCopy]...)
		p = p[toCopy:]
	}

	return total, nil
}

// Close flushes any remaining buffered bytes and finalizes the BlobDescriptor.
func (w *BlobWriteStream) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return nil
	}
	w.closed = true

	if len(w.buffer) > 0 || w.blockCount == 0 {
		if _, err := w.blobs.core.Append(w.buffer); err != nil {
			return fmt.Errorf("failed to flush final blob block: %w", err)
		}
		w.blockCount++
		w.buffer = nil
	}

	w.desc = &BlobDescriptor{
		BlockOffset: w.startBlock,
		BlockLength: w.blockCount,
		ByteOffset:  0,
		ByteLength:  w.totalBytes,
	}

	return nil
}

// Descriptor returns the finalized BlobDescriptor after Close() is called.
func (w *BlobWriteStream) Descriptor() *BlobDescriptor {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.desc
}
