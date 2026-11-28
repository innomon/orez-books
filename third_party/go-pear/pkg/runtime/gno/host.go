package gno

import "fmt"

// GeneratePearPkgSource constructs the GnoVM gno.land/p/pear host package reflecting live subsystems.
func GeneratePearPkgSource(hasHyperbee, hasAutobase, hasDrive bool, driveKeyHex string) string {
	return fmt.Sprintf(`package pear

var (
	_hasHyperbee = %t
	_hasAutobase = %t
	_hasDrive    = %t
	_driveKey    = %q
	_state       = make(map[string]string)
)

// Version returns the current Go-Pear engine version.
func Version() string {
	return "0.1.0-dev (gnovm)"
}

// RuntimeName returns the name of the execution runtime.
func RuntimeName() string {
	return "GnoVM Deterministic Virtual Machine"
}

// IsPear returns true in a Go-Pear execution context.
func IsPear() bool {
	return true
}

// FormatURI formats a 32-byte hex key into a pear:// link.
func FormatURI(keyHex string) string {
	return "pear://" + keyHex
}

// HasHyperbee returns true if Hyperbee distributed B-Tree indexing is available.
func HasHyperbee() bool {
	return _hasHyperbee
}

// HasAutobase returns true if Autobase multi-writer causal linearization is available.
func HasAutobase() bool {
	return _hasAutobase
}

// HasHyperdrive returns true if a Hyperdrive filesystem is mounted.
func HasHyperdrive() bool {
	return _hasDrive
}

// DriveKey returns the mounted Hyperdrive hex key.
func DriveKey() string {
	return _driveKey
}

// StateGet reads a contract state value.
func StateGet(key string) string {
	return _state[key]
}

// StateSet writes a contract state value.
func StateSet(key, value string) {
	_state[key] = value
}
`, hasHyperbee, hasAutobase, hasDrive, driveKeyHex)
}

// pearPkgSource provides default host bindings for standalone scripts.
var pearPkgSource = GeneratePearPkgSource(true, true, false, "")
