package corestore

import (
	"crypto/ed25519"
	"crypto/rand"

	"golang.org/x/crypto/blake2b"

	"go-pear/pkg/hypercore"
)

// GeneratePrimaryKey generates a new random 32-byte master seed for Corestore.
func GeneratePrimaryKey() ([32]byte, error) {
	var key [32]byte
	_, err := rand.Read(key[:])
	return key, err
}

// CreateKeyPair deterministically derives an Ed25519 KeyPair from primaryKey, namespace, and name.
// Formula: seed = BLAKE2b-256(key=primaryKey, input=[namespace || name]).
func CreateKeyPair(primaryKey [32]byte, namespace []byte, name string) (*hypercore.KeyPair, error) {
	h, err := blake2b.New256(primaryKey[:])
	if err != nil {
		return nil, err
	}

	if len(namespace) > 0 {
		h.Write(namespace)
	}
	h.Write([]byte(name))

	seed := h.Sum(nil)
	privKey := ed25519.NewKeyFromSeed(seed)
	pubKey := privKey.Public().(ed25519.PublicKey)

	var kp hypercore.KeyPair
	copy(kp.PublicKey[:], pubKey)
	copy(kp.SecretKey[:], privKey)

	return &kp, nil
}
