package hypercore

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"go-pear/pkg/compactenc"
)

func TestManifestV0RoundTrip(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}

	var pubBytes [32]byte
	copy(pubBytes[:], pub)

	m0 := &Manifest{
		Version: 0,
		Hash:    "blake2b",
		Quorum:  1,
		Signers: []Signer{
			{
				Signature: "ed25519",
				Namespace: DefaultNamespace,
				PublicKey: pubBytes,
			},
		},
	}

	sz := PreencodeManifest(m0)
	st := compactenc.NewAllocatedState(sz)
	if err := EncodeManifest(st, m0); err != nil {
		t.Fatalf("EncodeManifest v0 failed: %v", err)
	}

	decState := compactenc.NewState(st.Bytes())
	decM, err := DecodeManifest(decState)
	if err != nil {
		t.Fatalf("DecodeManifest v0 failed: %v", err)
	}

	if decM.Version != 0 || decM.Quorum != 1 || len(decM.Signers) != 1 {
		t.Fatalf("unexpected decoded v0 manifest: %+v", decM)
	}
	if decM.Signers[0].PublicKey != pubBytes {
		t.Errorf("expected public key %x, got %x", pubBytes, decM.Signers[0].PublicKey)
	}

	// Test signing verification
	mHash := ManifestHash(decM)
	treeHash := [32]byte{0x01, 0x02}
	treeSignable := TreeSignable(mHash, treeHash, 10, 0)
	sig := ed25519.Sign(priv, treeSignable)

	var sigBytes [64]byte
	copy(sigBytes[:], sig)

	proofs := []MultiSigInput{
		{
			Signer:    0,
			Signature: sigBytes,
		},
	}

	if err := decM.VerifySignatures(treeSignable, proofs); err != nil {
		t.Fatalf("VerifySignatures failed: %v", err)
	}
}

func TestManifestV1RoundTrip(t *testing.T) {
	pub1, _, _ := ed25519.GenerateKey(rand.Reader)
	pub2, _, _ := ed25519.GenerateKey(rand.Reader)

	var p1, p2 [32]byte
	copy(p1[:], pub1)
	copy(p2[:], pub2)

	m1 := &Manifest{
		Version:    1,
		Hash:       "blake2b",
		AllowPatch: true,
		Quorum:     2,
		Signers: []Signer{
			{Signature: "ed25519", Namespace: DefaultNamespace, PublicKey: p1},
			{Signature: "ed25519", Namespace: DefaultNamespace, PublicKey: p2},
		},
		Prologue: &Prologue{
			Hash:   [32]byte{0xaa, 0xbb},
			Length: 42,
		},
		Linked: [][32]byte{
			{0x11, 0x22},
		},
		UserData: []byte("custom app manifest metadata"),
	}

	sz := PreencodeManifest(m1)
	st := compactenc.NewAllocatedState(sz)
	if err := EncodeManifest(st, m1); err != nil {
		t.Fatalf("EncodeManifest v1 failed: %v", err)
	}

	decState := compactenc.NewState(st.Bytes())
	decM, err := DecodeManifest(decState)
	if err != nil {
		t.Fatalf("DecodeManifest v1 failed: %v", err)
	}

	if decM.Version != 1 || !decM.AllowPatch || decM.Quorum != 2 || len(decM.Signers) != 2 {
		t.Fatalf("unexpected decoded v1 manifest: %+v", decM)
	}
	if decM.Prologue == nil || decM.Prologue.Length != 42 {
		t.Fatalf("expected prologue length 42, got %v", decM.Prologue)
	}
	if len(decM.Linked) != 1 || string(decM.UserData) != "custom app manifest metadata" {
		t.Fatalf("userData mismatch")
	}
}
