package policy

import (
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func genTestKey(b byte) [32]byte {
	var k [32]byte
	for i := range k {
		k[i] = b
	}
	return k
}

func TestReplicationPolicy_ModeAllAllowed(t *testing.T) {
	pol := New(ModeAllAllowed)
	key1 := genTestKey(0x01)
	key2 := genTestKey(0x02)

	if !pol.IsAllowed(key1) {
		t.Errorf("expected key1 to be allowed in ModeAllAllowed")
	}
	if !pol.IsAllowed(key2) {
		t.Errorf("expected key2 to be allowed in ModeAllAllowed")
	}
}

func TestReplicationPolicy_ModeWhitelist(t *testing.T) {
	pol := New(ModeWhitelist)
	allowedKey := genTestKey(0xaa)
	blockedKey := genTestKey(0xbb)

	pol.AddWhitelist(allowedKey)

	if !pol.IsAllowed(allowedKey) {
		t.Errorf("expected whitelisted key to be allowed")
	}
	if pol.IsAllowed(blockedKey) {
		t.Errorf("expected non-whitelisted key to be blocked")
	}

	// Remove from whitelist
	pol.RemoveWhitelist(allowedKey)
	if pol.IsAllowed(allowedKey) {
		t.Errorf("expected removed key to be blocked")
	}
}

func TestReplicationPolicy_ModeBlacklist(t *testing.T) {
	pol := New(ModeBlacklist)
	normalKey := genTestKey(0x11)
	blockedKey := genTestKey(0x22)

	pol.AddBlacklist(blockedKey)

	if !pol.IsAllowed(normalKey) {
		t.Errorf("expected normal key to be allowed in blacklist mode")
	}
	if pol.IsAllowed(blockedKey) {
		t.Errorf("expected blacklisted key to be blocked")
	}

	// Remove from blacklist
	pol.RemoveBlacklist(blockedKey)
	if !pol.IsAllowed(blockedKey) {
		t.Errorf("expected removed key to be allowed again")
	}
}

func TestParseHexKey(t *testing.T) {
	validHex := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	k, err := ParseHexKey(validHex)
	if err != nil {
		t.Fatalf("unexpected error parsing valid hex: %v", err)
	}
	if hex.EncodeToString(k[:]) != validHex {
		t.Errorf("key mismatch: got %x want %s", k, validHex)
	}

	// With 0x prefix
	k2, err := ParseHexKey("0x" + validHex)
	if err != nil {
		t.Fatalf("unexpected error parsing hex with 0x prefix: %v", err)
	}
	if k2 != k {
		t.Errorf("prefixed hex mismatch")
	}

	// Invalid length
	if _, err := ParseHexKey("abcd"); err == nil {
		t.Errorf("expected error on short hex string")
	}

	// Invalid characters
	if _, err := ParseHexKey(strings.Repeat("z", 64)); err == nil {
		t.Errorf("expected error on non-hex characters")
	}
}

func TestLoadConfig_JSON(t *testing.T) {
	k1 := genTestKey(0x11)
	k2 := genTestKey(0x22)
	keyWhite := hex.EncodeToString(k1[:])
	keyBlack := hex.EncodeToString(k2[:])

	jsonStr := fmt.Sprintf(`{
		"mode": "whitelist",
		"whitelist": ["%s"],
		"blacklist": ["%s"]
	}`, keyWhite, keyBlack)

	cfg, err := LoadConfig(strings.NewReader(jsonStr))
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	pol, err := NewFromConfig(cfg)
	if err != nil {
		t.Fatalf("NewFromConfig failed: %v", err)
	}

	if pol.Mode() != ModeWhitelist {
		t.Errorf("expected mode whitelist, got %s", pol.Mode())
	}
	if !pol.IsAllowed(genTestKey(0x11)) {
		t.Errorf("expected keyWhite to be allowed")
	}
	if pol.IsAllowed(genTestKey(0x22)) {
		t.Errorf("expected keyBlack to be blocked")
	}
}

func TestConflictResolution_WhitelistPrecedence(t *testing.T) {
	k7 := genTestKey(0x77)
	key := hex.EncodeToString(k7[:])
	cfg := &Config{
		Mode:      "blacklist",
		Whitelist: []string{key},
		Blacklist: []string{key},
	}

	pol, err := NewFromConfig(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// In deny-overrides-allow precedence, if key was in both, blacklist wins and key is denied
	if pol.IsAllowed(genTestKey(0x77)) {
		t.Errorf("expected key in both to be blocked due to deny-overrides-allow precedence")
	}

	// Test invalid mode fails explicitly
	if err := pol.SetMode("invalid_mode"); err == nil {
		t.Errorf("expected error when setting invalid mode")
	}
}

func TestReplicationPolicy_Concurrency(t *testing.T) {
	pol := New(ModeWhitelist)
	var wg sync.WaitGroup

	keyA := genTestKey(0x0a)
	keyB := genTestKey(0x0b)

	// Concurrent readers and writers
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func(id int) {
			defer wg.Done()
			if id%2 == 0 {
				pol.AddWhitelist(keyA)
			} else {
				pol.RemoveWhitelist(keyA)
			}
		}(i)

		go func() {
			defer wg.Done()
			_ = pol.IsAllowed(keyA)
			_ = pol.IsAllowed(keyB)
			_ = pol.Mode()
		}()
	}

	wg.Wait()
}
