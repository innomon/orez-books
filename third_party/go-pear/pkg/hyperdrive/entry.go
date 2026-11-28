package hyperdrive

import (
	"fmt"
	"path"
	"strings"
	"time"

	"go-pear/pkg/compactenc"
)

const (
	flagExecutable = 1 << 0 // 0x01
	flagLink       = 1 << 1 // 0x02
	flagBlob       = 1 << 2 // 0x04
	flagMetadata   = 1 << 3 // 0x08
)

// Entry holds the file metadata stored in the Hyperdrive metadata Hyperbee.
type Entry struct {
	Path       string          `json:"path"`
	Executable bool            `json:"executable"`
	LinkName   string          `json:"linkname,omitempty"`
	Blob       *BlobDescriptor `json:"blob,omitempty"`
	Metadata   []byte          `json:"metadata,omitempty"`
	Mtime      int64           `json:"mtime"`
	Ctime      int64           `json:"ctime"`

	// Compatibility fields
	Size        uint64   `json:"size"`
	Blocks      uint64   `json:"blocks"`
	BlockOffset uint64   `json:"block_offset"`
	Hash        [32]byte `json:"hash,omitempty"`
}

// NormalizePath normalizes a file path to canonical workspace-relative format with leading slash.
func NormalizePath(p string) string {
	cleaned := path.Clean("/" + strings.TrimSpace(p))
	if cleaned == "." || cleaned == "" {
		return "/"
	}
	return cleaned
}

// EncodeEntry serializes an Entry into compact binary format.
func EncodeEntry(e *Entry) ([]byte, error) {
	if e == nil {
		return nil, fmt.Errorf("cannot encode nil entry")
	}

	normPath := NormalizePath(e.Path)
	var flags uint64

	if e.Executable {
		flags |= flagExecutable
	}
	if e.LinkName != "" {
		flags |= flagLink
	}
	if e.Blob != nil {
		flags |= flagBlob
	}
	if len(e.Metadata) > 0 {
		flags |= flagMetadata
	}

	size := compactenc.PreencodeString(normPath) +
		compactenc.PreencodeUint(flags)

	if e.Blob != nil {
		size += PreencodeBlobDescriptor(e.Blob)
	}
	if e.LinkName != "" {
		size += compactenc.PreencodeString(e.LinkName)
	}
	size += compactenc.PreencodeInt(e.Mtime) +
		compactenc.PreencodeInt(e.Ctime)

	if len(e.Metadata) > 0 {
		size += compactenc.PreencodeBuffer(e.Metadata)
	}

	state := compactenc.NewAllocatedState(size)
	if err := compactenc.EncodeString(state, normPath); err != nil {
		return nil, err
	}
	if err := compactenc.EncodeUint(state, flags); err != nil {
		return nil, err
	}

	if e.Blob != nil {
		if err := EncodeBlobDescriptor(state, e.Blob); err != nil {
			return nil, err
		}
	}
	if e.LinkName != "" {
		if err := compactenc.EncodeString(state, e.LinkName); err != nil {
			return nil, err
		}
	}

	if err := compactenc.EncodeInt(state, e.Mtime); err != nil {
		return nil, err
	}
	if err := compactenc.EncodeInt(state, e.Ctime); err != nil {
		return nil, err
	}

	if len(e.Metadata) > 0 {
		if err := compactenc.EncodeBuffer(state, e.Metadata); err != nil {
			return nil, err
		}
	}

	return state.Bytes(), nil
}

// DecodeEntry deserializes an Entry from compact binary format.
func DecodeEntry(data []byte) (*Entry, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty entry data")
	}

	state := compactenc.NewState(data)

	p, err := compactenc.DecodeString(state)
	if err != nil {
		return nil, fmt.Errorf("failed to decode path: %w", err)
	}

	flags, err := compactenc.DecodeUint(state)
	if err != nil {
		return nil, fmt.Errorf("failed to decode flags: %w", err)
	}

	entry := &Entry{
		Path:       NormalizePath(p),
		Executable: flags&flagExecutable != 0,
	}

	if flags&flagBlob != 0 {
		blob, err := DecodeBlobDescriptor(state)
		if err != nil {
			return nil, fmt.Errorf("failed to decode blob descriptor: %w", err)
		}
		entry.Blob = blob
		entry.Size = blob.ByteLength
		entry.Blocks = blob.BlockLength
		entry.BlockOffset = blob.BlockOffset
	}

	if flags&flagLink != 0 {
		link, err := compactenc.DecodeString(state)
		if err != nil {
			return nil, fmt.Errorf("failed to decode linkname: %w", err)
		}
		entry.LinkName = link
	}

	mtime, err := compactenc.DecodeInt(state)
	if err != nil {
		mtime = time.Now().Unix()
	}
	entry.Mtime = mtime

	ctime, err := compactenc.DecodeInt(state)
	if err != nil {
		ctime = mtime
	}
	entry.Ctime = ctime

	if flags&flagMetadata != 0 {
		meta, err := compactenc.DecodeBuffer(state)
		if err != nil {
			return nil, fmt.Errorf("failed to decode metadata: %w", err)
		}
		entry.Metadata = meta
	}

	return entry, nil
}
