package interop

import (
	"encoding/json"
	"io"
	"testing"

	"go-pear/pkg/hyperdrive"
)

type nodeJSEntryResponse struct {
	Path       string `json:"path"`
	Executable bool   `json:"executable"`
	HasBlob    bool   `json:"hasBlob"`
	Blob       struct {
		BlockOffset uint64 `json:"blockOffset"`
		BlockLength uint64 `json:"blockLength"`
		ByteOffset  uint64 `json:"byteOffset"`
		ByteLength  uint64 `json:"byteLength"`
	} `json:"blob"`
}

func TestHyperdriveNodeJSInterop(t *testing.T) {
	if !CheckNodeAvailable() {
		t.Skip("node.js is not installed, skipping cross-language test")
	}

	peer, err := SpawnNodePeer("hyperdrive_peer.js")
	if err != nil {
		t.Fatalf("failed to spawn node peer: %v", err)
	}
	defer peer.Close()

	conn, err := peer.Connect()
	if err != nil {
		t.Fatalf("failed to connect to node peer: %v", err)
	}
	defer conn.Close()

	// Create and encode a Hyperdrive entry
	entry := &hyperdrive.Entry{
		Path:       "/public/assets/bundle.js",
		Executable: true,
		Blob: &hyperdrive.BlobDescriptor{
			BlockOffset: 5,
			BlockLength: 12,
			ByteOffset:  0,
			ByteLength:  750000,
		},
		Mtime: 1700000000,
		Ctime: 1700000000,
	}

	data, err := hyperdrive.EncodeEntry(entry)
	if err != nil {
		t.Fatalf("EncodeEntry failed: %v", err)
	}

	// Send cmd 0x01 + entry bytes
	req := append([]byte{0x01}, data...)
	if _, err := conn.Write(req); err != nil {
		t.Fatalf("failed to send entry to node peer: %v", err)
	}

	statusBuf := make([]byte, 1)
	if _, err := io.ReadFull(conn, statusBuf); err != nil {
		t.Fatalf("failed to read status: %v", err)
	}
	if statusBuf[0] != 0x00 {
		t.Fatalf("Node.js peer reported decoding error")
	}

	respBuf := make([]byte, 1024)
	n, err := conn.Read(respBuf)
	if err != nil {
		t.Fatalf("failed to read JSON response: %v", err)
	}

	var nodeResp nodeJSEntryResponse
	if err := json.Unmarshal(respBuf[:n], &nodeResp); err != nil {
		t.Fatalf("failed to unmarshal JSON response (%s): %v", string(respBuf[:n]), err)
	}

	if nodeResp.Path != entry.Path || !nodeResp.Executable || !nodeResp.HasBlob {
		t.Errorf("Node.js decoded entry mismatch: %+v vs %+v", nodeResp, entry)
	}
	if nodeResp.Blob.BlockOffset != entry.Blob.BlockOffset ||
		nodeResp.Blob.BlockLength != entry.Blob.BlockLength ||
		nodeResp.Blob.ByteLength != entry.Blob.ByteLength {
		t.Errorf("Node.js decoded blob descriptor mismatch: %+v vs %+v", nodeResp.Blob, entry.Blob)
	}
}
