package interop

import (
	"bytes"
	"io"
	"testing"
	"time"
)

func TestHyperswarmTransportInterop(t *testing.T) {
	if !CheckNodeAvailable() {
		t.Skip("node.js is not installed, skipping cross-language test")
	}

	peer, err := SpawnNodePeer("hyperswarm_peer.js")
	if err != nil {
		t.Fatalf("failed to spawn hyperswarm peer: %v", err)
	}
	defer peer.Close()

	conn, err := peer.Connect()
	if err != nil {
		t.Fatalf("failed to connect to node peer: %v", err)
	}
	defer conn.Close()

	payload := []byte("Hyperswarm transport frame payload")
	if _, err := conn.Write(payload); err != nil {
		t.Fatalf("failed to write payload to node peer: %v", err)
	}

	recvBuf := make([]byte, len(payload)+1)
	if _, err := io.ReadFull(conn, recvBuf); err != nil {
		t.Fatalf("failed to read echo from node peer: %v", err)
	}

	if recvBuf[0] != 0xAA || !bytes.Equal(recvBuf[1:], payload) {
		t.Errorf("echoed payload mismatch: got %v, expected prefix 0xAA and %q", recvBuf, payload)
	}

	time.Sleep(50 * time.Millisecond)
}
