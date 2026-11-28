package hyperdht

import (
	"context"
	"testing"
	"time"
)

func TestNATProbingLoopback(t *testing.T) {
	// Node 1 (Bootstrap server)
	n1, err := NewDHT(Config{Port: 0})
	if err != nil {
		t.Fatalf("NewDHT n1 failed: %v", err)
	}
	defer n1.Close()

	// Node 2 (Client with n1 as bootstrap)
	n2, err := NewDHT(Config{
		Port:      0,
		Bootstrap: []string{n1.Addr().String()},
	})
	if err != nil {
		t.Fatalf("NewDHT n2 failed: %v", err)
	}
	defer n2.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	profile, err := n2.ProbeNAT(ctx)
	if err != nil {
		t.Fatalf("ProbeNAT failed: %v", err)
	}

	if profile.Type == NATUnknown {
		t.Errorf("expected classified NAT type, got NATUnknown")
	}

	if profile.Type.String() == "" {
		t.Errorf("expected formatted NAT type string")
	}
}
