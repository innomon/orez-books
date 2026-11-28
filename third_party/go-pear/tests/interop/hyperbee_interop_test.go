package interop

import (
	"bytes"
	"io"
	"testing"

	"go-pear/pkg/compactenc"
	"go-pear/pkg/hyperbee"
)

func TestHyperbeeNodeJSInterop(t *testing.T) {
	if !CheckNodeAvailable() {
		t.Skip("node.js is not installed, skipping cross-language test")
	}

	peer, err := SpawnNodePeer("hyperbee_peer.js")
	if err != nil {
		t.Fatalf("failed to spawn node peer: %v", err)
	}
	defer peer.Close()

	conn, err := peer.Connect()
	if err != nil {
		t.Fatalf("failed to connect to node peer: %v", err)
	}
	defer conn.Close()

	// 1. Verify Header Block 0 Wire Format
	hdr := &hyperbee.Header{
		Protocol: hyperbee.HeaderProtocolID,
		Version:  hyperbee.HeaderVersion,
		Metadata: []byte("test-metadata"),
	}
	szHdr := hyperbee.PreencodeHeader(hdr)
	stHdr := compactenc.NewAllocatedState(szHdr)
	hyperbee.EncodeHeader(stHdr, hdr)
	hdrBytes := stHdr.Bytes()

	// Send cmd 0x01 + hdrBytes
	req := append([]byte{0x01}, hdrBytes...)
	if _, err := conn.Write(req); err != nil {
		t.Fatalf("failed to write header verification request: %v", err)
	}

	res := make([]byte, 1)
	if _, err := io.ReadFull(conn, res); err != nil {
		t.Fatalf("failed to read response: %v", err)
	}
	if res[0] != 0x00 {
		t.Errorf("Node.js peer rejected Header Block 0 format")
	}

	// 2. Verify B-Tree Node Encoding
	node := &hyperbee.Node{
		Seq: 1,
		Keys: []*hyperbee.KeyVal{
			{Seq: 1, Key: []byte("/app/config.json"), Value: []byte(`{"port":80}`)},
			{Seq: 2, Key: []byte("/app/index.html"), Value: []byte(`<h1>Hello</h1>`)},
		},
		Children: []uint64{2, 3, 4},
	}

	sz := hyperbee.PreencodeNode(node)
	st := compactenc.NewAllocatedState(sz)
	hyperbee.EncodeNode(st, node)
	nodeBytes := st.Bytes()

	// Send cmd 0x02 + nodeBytes (Echo test)
	echoReq := append([]byte{0x02}, nodeBytes...)
	if _, err := conn.Write(echoReq); err != nil {
		t.Fatalf("failed to write echo request: %v", err)
	}

	echoResp := make([]byte, len(nodeBytes)+1)
	if _, err := io.ReadFull(conn, echoResp); err != nil {
		t.Fatalf("failed to read echo response: %v", err)
	}
	if echoResp[0] != 0x00 || !bytes.Equal(echoResp[1:], nodeBytes) {
		t.Errorf("echoed node bytes mismatch")
	}

	// Decode node on Go side
	decoded, err := hyperbee.DecodeNode(echoResp[1:])
	if err != nil {
		t.Fatalf("failed to decode node: %v", err)
	}
	if decoded.Seq != node.Seq || len(decoded.Keys) != len(node.Keys) || len(decoded.Children) != len(node.Children) {
		t.Errorf("decoded node mismatch: %+v vs %+v", decoded, node)
	}
}
