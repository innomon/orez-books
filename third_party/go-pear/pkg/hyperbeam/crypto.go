package hyperbeam

import (
	"golang.org/x/crypto/blake2b"
)

// TopicDomain is the keyed BLAKE2b domain key used for HyperDHT topic derivation.
var TopicDomain = []byte("hyperbeam")

// KeyDomain is the keyed BLAKE2b domain key used for end-to-end secret key derivation.
var KeyDomain = []byte("hyperbeam/encryption")

// DeriveTopic derives a deterministic 32-byte HyperDHT rendezvous topic from a passphrase.
func DeriveTopic(passphrase string) [32]byte {
	norm := NormalizePassphrase(passphrase)
	h, err := blake2b.New256(TopicDomain)
	if err != nil {
		// Fallback to unkeyed hash in the impossible case of initialization failure
		return blake2b.Sum256([]byte(norm))
	}
	h.Write([]byte(norm))
	var topic [32]byte
	copy(topic[:], h.Sum(nil))
	return topic
}

// DeriveEncryptionKey derives a 32-byte shared secret key from a passphrase.
func DeriveEncryptionKey(passphrase string) [32]byte {
	norm := NormalizePassphrase(passphrase)
	h, err := blake2b.New256(KeyDomain)
	if err != nil {
		return blake2b.Sum256([]byte(norm))
	}
	h.Write([]byte(norm))
	var key [32]byte
	copy(key[:], h.Sum(nil))
	return key
}
