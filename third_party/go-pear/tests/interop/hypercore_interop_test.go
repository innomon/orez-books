package interop

import (
	"encoding/json"
	"io"
	"testing"
	"time"

	"go-pear/pkg/compactenc"
	"go-pear/pkg/hypercore"
)

func TestHypercoreNodeJSReplicationInterop(t *testing.T) {
	if !CheckNodeAvailable() {
		t.Skip("node.js is not installed, skipping cross-language test")
	}

	blocks := []string{
		"block-0: interoperable hypercore log",
		"block-1: pure Go and JS wire compatibility",
		"block-2: verified merklized stream",
	}
	blocksJSON, _ := json.Marshal(blocks)

	peer, err := SpawnNodePeer("hypercore_peer.js", "--blocks="+string(blocksJSON))
	if err != nil {
		t.Fatalf("failed to spawn node peer: %v", err)
	}
	defer peer.Close()

	conn, err := peer.Connect()
	if err != nil {
		t.Fatalf("failed to connect to node peer: %v", err)
	}
	defer conn.Close()

	// 1. Read Synchronize message from Node.js peer
	// Read frame length
	lenBuf := make([]byte, 1)
	if _, err := io.ReadFull(conn, lenBuf); err != nil {
		t.Fatalf("failed to read sync frame len: %v", err)
	}
	frameLen := int(lenBuf[0])
	frame := make([]byte, frameLen)
	if _, err := io.ReadFull(conn, frame); err != nil {
		t.Fatalf("failed to read sync frame: %v", err)
	}

	msgType := frame[0]
	if msgType != 0x00 { // Synchronize
		t.Fatalf("expected Synchronize message (0x00), got 0x%02x", msgType)
	}

	// 2. Send Request for block 1
	// Msg 1: Request (id=1, index=1)
	st := compactenc.NewAllocatedState(compactenc.PreencodeUint(1) + compactenc.PreencodeUint(1))
	_ = compactenc.EncodeUint(st, 1) // reqId
	_ = compactenc.EncodeUint(st, 1) // blockIndex
	reqFrame := append([]byte{byte(len(st.Bytes()) + 1), hypercore.TypeRequest}, st.Bytes()...)

	if _, err := conn.Write(reqFrame); err != nil {
		t.Fatalf("failed to send request frame: %v", err)
	}

	// 3. Read Data response from Node.js peer
	if _, err := io.ReadFull(conn, lenBuf); err != nil {
		t.Fatalf("failed to read data frame len: %v", err)
	}
	dataFrameLen := int(lenBuf[0])
	dataFrame := make([]byte, dataFrameLen)
	if _, err := io.ReadFull(conn, dataFrame); err != nil {
		t.Fatalf("failed to read data frame: %v", err)
	}

	if dataFrame[0] != 0x03 { // Msg 3: Data
		t.Fatalf("expected Data message (0x03), got 0x%02x", dataFrame[0])
	}

	// Verify received block payload
	decState := compactenc.NewState(dataFrame[1:])
	reqId, _ := compactenc.DecodeUint(decState)
	fork, _ := compactenc.DecodeUint(decState)
	blockIdx, _ := compactenc.DecodeUint(decState)
	byteLen, _ := compactenc.DecodeUint(decState)
	data := decState.Buffer[decState.Start : decState.Start+int(byteLen)]

	if reqId != 1 || fork != 0 || blockIdx != 1 {
		t.Errorf("unexpected data message headers: reqId=%d, fork=%d, blockIdx=%d", reqId, fork, blockIdx)
	}
	if string(data) != blocks[1] {
		t.Errorf("block content mismatch:\nexpected: %q\ngot:      %q", blocks[1], string(data))
	}

	// 4. Test Go Hypercore instance integration
	core := hypercore.New(nil, nil)
	for _, b := range blocks {
		_, _ = core.Append([]byte(b))
	}
	if core.Length() != uint64(len(blocks)) {
		t.Errorf("go core length mismatch: %d", core.Length())
	}

	time.Sleep(100 * time.Millisecond)
}
