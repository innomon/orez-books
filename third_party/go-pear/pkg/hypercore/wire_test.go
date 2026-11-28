package hypercore

import (
	"bytes"
	"testing"

	"go-pear/pkg/compactenc"
)

func TestWireHandshake(t *testing.T) {
	h := Handshake{
		Seeks:      true,
		Capability: [32]byte{0x01, 0x02, 0x03},
	}
	sz := PreencodeHandshake(h)
	st := compactenc.NewAllocatedState(sz)
	if err := EncodeHandshake(st, h); err != nil {
		t.Fatalf("EncodeHandshake failed: %v", err)
	}

	decSt := compactenc.NewState(st.Bytes())
	decH, err := DecodeHandshake(decSt)
	if err != nil {
		t.Fatalf("DecodeHandshake failed: %v", err)
	}
	if decH.Seeks != h.Seeks || decH.Capability != h.Capability {
		t.Fatalf("Handshake mismatch: %+v vs %+v", decH, h)
	}
}

func TestWireSync(t *testing.T) {
	s := Sync{
		Fork:         1,
		Length:       100,
		RemoteLength: 95,
		CanUpgrade:   true,
		Uploading:    true,
		Downloading:  true,
		HasManifest:  true,
		AllowPush:    true,
	}
	sz := PreencodeSync(s)
	st := compactenc.NewAllocatedState(sz)
	if err := EncodeSync(st, s); err != nil {
		t.Fatalf("EncodeSync failed: %v", err)
	}

	decSt := compactenc.NewState(st.Bytes())
	decS, err := DecodeSync(decSt)
	if err != nil {
		t.Fatalf("DecodeSync failed: %v", err)
	}
	if decS != s {
		t.Fatalf("Sync mismatch: %+v vs %+v", decS, s)
	}
}

func TestWireRequestAndCancel(t *testing.T) {
	req := Request{
		ID:       42,
		Fork:     2,
		Block:    &RequestBlock{Index: 10, Nodes: 3},
		Hash:     &RequestBlock{Index: 12, Nodes: 1},
		Seek:     &RequestSeek{Bytes: 1024, Padding: 0},
		Upgrade:  &RequestUpgrade{Start: 0, Length: 20},
		Manifest: true,
		Priority: 1,
	}
	sz := PreencodeRequest(req)
	st := compactenc.NewAllocatedState(sz)
	if err := EncodeRequest(st, req); err != nil {
		t.Fatalf("EncodeRequest failed: %v", err)
	}

	decSt := compactenc.NewState(st.Bytes())
	decReq, err := DecodeRequest(decSt)
	if err != nil {
		t.Fatalf("DecodeRequest failed: %v", err)
	}
	if decReq.ID != 42 || decReq.Fork != 2 || !decReq.Manifest || decReq.Priority != 1 {
		t.Fatalf("Request header mismatch: %+v", decReq)
	}
	if decReq.Block == nil || decReq.Block.Index != 10 || decReq.Block.Nodes != 3 {
		t.Fatalf("Block request mismatch: %+v", decReq.Block)
	}

	// Test Cancel
	cancel := Cancel{Request: 42}
	szC := PreencodeCancel(cancel)
	stC := compactenc.NewAllocatedState(szC)
	if err := EncodeCancel(stC, cancel); err != nil {
		t.Fatalf("EncodeCancel failed: %v", err)
	}
	decStC := compactenc.NewState(stC.Bytes())
	decCancel, err := DecodeCancel(decStC)
	if err != nil {
		t.Fatalf("DecodeCancel failed: %v", err)
	}
	if decCancel.Request != 42 {
		t.Fatalf("Cancel mismatch: %d", decCancel.Request)
	}
}

func TestWireData(t *testing.T) {
	d := Data{
		Request: 1,
		Fork:    0,
		Block: &DataBlock{
			Index: 5,
			Value: []byte("payload data"),
			Nodes: []Node{
				{Index: 10, Size: 128, Hash: [32]byte{0xaa}},
			},
		},
		Hash: &DataHash{
			Index: 6,
			Nodes: []Node{
				{Index: 12, Size: 256, Hash: [32]byte{0xbb}},
			},
		},
		Seek: &DataSeek{
			Bytes: 2048,
			Nodes: []Node{},
		},
		Upgrade: &DataUpgrade{
			Start:           0,
			Length:          10,
			Nodes:           []Node{{Index: 1, Size: 64, Hash: [32]byte{0xcc}}},
			AdditionalNodes: []Node{},
			Signature:       []byte("dummy signature"),
		},
		Manifest: &Manifest{
			Version: 0,
			Hash:    "blake2b",
			Quorum:  1,
			Signers: []Signer{
				{Signature: "ed25519", Namespace: DefaultNamespace, PublicKey: [32]byte{0xdd}},
			},
		},
	}

	sz := PreencodeData(d)
	st := compactenc.NewAllocatedState(sz)
	if err := EncodeData(st, d); err != nil {
		t.Fatalf("EncodeData failed: %v", err)
	}

	decSt := compactenc.NewState(st.Bytes())
	decD, err := DecodeData(decSt)
	if err != nil {
		t.Fatalf("DecodeData failed: %v", err)
	}
	if decD.Request != 1 || decD.Fork != 0 {
		t.Fatalf("Data header mismatch: %+v", decD)
	}
	if decD.Block == nil || string(decD.Block.Value) != "payload data" || len(decD.Block.Nodes) != 1 {
		t.Fatalf("Data block mismatch: %+v", decD.Block)
	}
	if decD.Upgrade == nil || !bytes.Equal(decD.Upgrade.Signature, []byte("dummy signature")) {
		t.Fatalf("Data upgrade mismatch: %+v", decD.Upgrade)
	}
	if decD.Manifest == nil || len(decD.Manifest.Signers) != 1 {
		t.Fatalf("Data manifest mismatch: %+v", decD.Manifest)
	}
}

func TestWireNoDataWantBitfieldRangeExtension(t *testing.T) {
	// NoData
	nd := NoData{Request: 99, Reason: 1}
	szND := PreencodeNoData(nd)
	stND := compactenc.NewAllocatedState(szND)
	_ = EncodeNoData(stND, nd)
	decND, err := DecodeNoData(compactenc.NewState(stND.Bytes()))
	if err != nil || decND != nd {
		t.Fatalf("NoData mismatch: %v, err: %v", decND, err)
	}

	// Want & Unwant
	w := Want{Start: 10, Length: 5, Any: true}
	szW := PreencodeWant(w)
	stW := compactenc.NewAllocatedState(szW)
	_ = EncodeWant(stW, w)
	decW, err := DecodeWant(compactenc.NewState(stW.Bytes()))
	if err != nil || decW != w {
		t.Fatalf("Want mismatch: %v, err: %v", decW, err)
	}

	// Bitfield
	bf := BitfieldMessage{Start: 0, Bitfield: []uint32{0b1101, 0b1111}}
	szBF := PreencodeBitfield(bf)
	stBF := compactenc.NewAllocatedState(szBF)
	_ = EncodeBitfield(stBF, bf)
	decBF, err := DecodeBitfield(compactenc.NewState(stBF.Bytes()))
	if err != nil || decBF.Start != 0 || len(decBF.Bitfield) != 2 || decBF.Bitfield[0] != 0b1101 {
		t.Fatalf("Bitfield mismatch: %v, err: %v", decBF, err)
	}

	// Range
	rng := RangeMessage{Drop: false, Start: 20, Length: 100}
	szRng := PreencodeRange(rng)
	stRng := compactenc.NewAllocatedState(szRng)
	_ = EncodeRange(stRng, rng)
	decRng, err := DecodeRange(compactenc.NewState(stRng.Bytes()))
	if err != nil || decRng != rng {
		t.Fatalf("Range mismatch: %v, err: %v", decRng, err)
	}

	// Extension
	ext := ExtensionMessage{Name: "pear-ping", Message: []byte("pong")}
	szExt := PreencodeExtension(ext)
	stExt := compactenc.NewAllocatedState(szExt)
	_ = EncodeExtension(stExt, ext)
	decExt, err := DecodeExtension(compactenc.NewState(stExt.Bytes()))
	if err != nil || decExt.Name != "pear-ping" || string(decExt.Message) != "pong" {
		t.Fatalf("Extension mismatch: %v, err: %v", decExt, err)
	}
}
