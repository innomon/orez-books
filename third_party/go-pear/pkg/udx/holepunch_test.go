package udx

import (
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

func TestSTUNRequestCreationAndResponseParsing(t *testing.T) {
	req, txID, err := CreateSTUNBindingRequest()
	if err != nil {
		t.Fatalf("CreateSTUNBindingRequest failed: %v", err)
	}
	if len(req) != 20 {
		t.Fatalf("expected 20-byte request, got %d", len(req))
	}

	// Synthesize a valid STUN Binding Response with XOR-MAPPED-ADDRESS attribute
	resp := make([]byte, 32)
	binary.BigEndian.PutUint16(resp[0:2], stunBindingResp)
	binary.BigEndian.PutUint16(resp[2:4], 12) // attribute length
	binary.BigEndian.PutUint32(resp[4:8], stunMagicCookie)
	copy(resp[8:20], txID[:])

	// Attribute: XOR-MAPPED-ADDRESS (0x0020), length 8
	binary.BigEndian.PutUint16(resp[20:22], attrXORMapped)
	binary.BigEndian.PutUint16(resp[22:24], 8)
	resp[24] = 0x00 // reserved
	resp[25] = 0x01 // IPv4

	// Expected port: 12345
	expectedPort := 12345
	binary.BigEndian.PutUint16(resp[26:28], uint16(expectedPort)^uint16(stunMagicCookie>>16))

	// Expected IP: 203.0.113.195
	expectedIP := net.IPv4(203, 0, 113, 195).To4()
	rawIP := binary.BigEndian.Uint32(expectedIP)
	binary.BigEndian.PutUint32(resp[28:32], rawIP^stunMagicCookie)

	addr, err := ParseSTUNBindingResponse(resp, txID)
	if err != nil {
		t.Fatalf("ParseSTUNBindingResponse failed: %v", err)
	}

	if addr.Port != expectedPort {
		t.Errorf("expected port %d, got %d", expectedPort, addr.Port)
	}
	if !addr.IP.Equal(expectedIP) {
		t.Errorf("expected IP %v, got %v", expectedIP, addr.IP)
	}
}

func TestResolveLocalCandidates(t *testing.T) {
	candidates, err := ResolveLocalCandidates(9000)
	if err != nil {
		t.Fatalf("ResolveLocalCandidates failed: %v", err)
	}
	// Verify candidates format
	for _, c := range candidates {
		if c.Port != 9000 {
			t.Errorf("expected port 9000, got %d", c.Port)
		}
		if c.IP.IsLoopback() {
			t.Errorf("unexpected loopback candidate: %v", c.IP)
		}
	}
}

func TestResolveCandidatesFallback(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	// Use unreachable STUN server to verify graceful fallback
	cands, err := ResolveCandidates(ctx, 8080, "127.0.0.1:1")
	if err != nil {
		t.Fatalf("ResolveCandidates returned error: %v", err)
	}
	if len(cands) == 0 {
		t.Fatalf("expected at least fallback candidate, got 0")
	}
}
