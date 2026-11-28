package tests

import (
	"bytes"
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"go-pear/pkg/hypercore"
	"go-pear/pkg/hyperswarm"
	"go-pear/pkg/policy"
	"go-pear/pkg/protomux"
)

func TestReplicationGating_EndToEnd(t *testing.T) {
	// Generate keypair for shared Hypercore
	kp, err := hypercore.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	testData0 := []byte("Block 0: Pear Distributed Hypercore")
	testData1 := []byte("Block 1: Access Controlled Replication")

	// ==========================================
	// Scenario 1: Whitelist Mode - Permitted Peer
	// ==========================================
	t.Run("Whitelist_PermittedPeer", func(t *testing.T) {
		core1 := hypercore.New(kp, nil)
		core2 := hypercore.New(kp, nil)
		_, _ = core1.Append(testData0)
		_, _ = core1.Append(testData1)

		topic := core1.DiscoveryKey

		// Node 2 (Client)
		s2, err := hyperswarm.New(hyperswarm.SwarmOptions{Port: 0})
		if err != nil {
			t.Fatalf("New s2 failed: %v", err)
		}
		defer s2.Close()

		// Node 1 (Server): Whitelist allows s2
		pol1 := policy.New(policy.ModeWhitelist)
		pol1.AddWhitelist(s2.KeyPair.Public)

		s1, err := hyperswarm.New(hyperswarm.SwarmOptions{
			Port:       0,
			Authorizer: pol1.IsAllowed,
		})
		if err != nil {
			t.Fatalf("New s1 failed: %v", err)
		}
		defer s1.Close()

		var handshakeHash [32]byte
		handshakeHash[0] = 0x11

		var wg sync.WaitGroup
		wg.Add(1)
		var peer2 *hypercore.ReplicatorPeer

		s1.OnConnection(func(conn net.Conn, peer *hyperswarm.PeerConnection) {
			if !pol1.IsAllowed(peer.RemotePublicKey) {
				_ = conn.Close()
				return
			}
			mux := protomux.NewMultiplexer(conn)
			_, _ = core1.AttachReplicator(mux, peer.IsInitiator, handshakeHash)
		})

		s2.OnConnection(func(conn net.Conn, peer *hyperswarm.PeerConnection) {
			mux := protomux.NewMultiplexer(conn)
			p, aErr := core2.AttachReplicator(mux, peer.IsInitiator, handshakeHash)
			if aErr == nil {
				peer2 = p
				wg.Done()
			}
		})

		_, _ = s1.Join(topic, hyperswarm.DiscoveryOptions{Server: true, Client: false})
		_, _ = s2.Join(topic, hyperswarm.DiscoveryOptions{Server: false, Client: true})

		// Connect direct to bootstrap connection
		_, err = s2.ConnectDirect("127.0.0.1", s1.Port(), topic)
		if err != nil {
			t.Fatalf("s2 ConnectDirect failed: %v", err)
		}

		connected := make(chan struct{})
		go func() {
			wg.Wait()
			close(connected)
		}()

		select {
		case <-connected:
			// Connected
		case <-time.After(3 * time.Second):
			t.Fatalf("timeout waiting for whitelisted connection")
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		time.Sleep(50 * time.Millisecond)
		b0, err := peer2.RequestBlock(ctx, 0)
		if err != nil {
			t.Fatalf("RequestBlock(0) failed: %v", err)
		}
		if !bytes.Equal(b0, testData0) {
			t.Errorf("block 0 mismatch: %s", b0)
		}
	})

	// ==========================================
	// Scenario 2: Whitelist Mode - Denied Peer
	// ==========================================
	t.Run("Whitelist_DeniedPeer", func(t *testing.T) {
		core1 := hypercore.New(kp, nil)
		_, _ = core1.Append(testData0)
		topic := core1.DiscoveryKey

		// Node 2 (Client)
		s2, err := hyperswarm.New(hyperswarm.SwarmOptions{Port: 0})
		if err != nil {
			t.Fatalf("New s2 failed: %v", err)
		}
		defer s2.Close()

		// Node 1 (Server): Whitelist does NOT contain s2
		pol1 := policy.New(policy.ModeWhitelist)
		var otherKey [32]byte
		otherKey[0] = 0xfa
		pol1.AddWhitelist(otherKey)

		s1ReceivedConn := make(chan struct{}, 1)

		s1, err := hyperswarm.New(hyperswarm.SwarmOptions{
			Port:       0,
			Authorizer: pol1.IsAllowed,
		})
		if err != nil {
			t.Fatalf("New s1 failed: %v", err)
		}
		defer s1.Close()

		s1.OnConnection(func(conn net.Conn, peer *hyperswarm.PeerConnection) {
			s1ReceivedConn <- struct{}{}
		})

		// s2 attempts to connect to s1
		_, _ = s2.ConnectDirect("127.0.0.1", s1.Port(), topic)

		select {
		case <-s1ReceivedConn:
			t.Fatalf("s1 unexpectedly accepted connection from non-whitelisted node")
		case <-time.After(300 * time.Millisecond):
			// Success: s1 dropped s2 connection
		}
	})

	// ==========================================
	// Scenario 3: Blacklist Mode - Blocked Peer
	// ==========================================
	t.Run("Blacklist_BlockedPeer", func(t *testing.T) {
		core1 := hypercore.New(kp, nil)
		topic := core1.DiscoveryKey

		// Node 2 (Client)
		s2, err := hyperswarm.New(hyperswarm.SwarmOptions{Port: 0})
		if err != nil {
			t.Fatalf("New s2 failed: %v", err)
		}
		defer s2.Close()

		// Node 1 (Server): Blacklists s2
		pol1 := policy.New(policy.ModeBlacklist)
		pol1.AddBlacklist(s2.KeyPair.Public)

		s1ReceivedConn := make(chan struct{}, 1)

		s1, err := hyperswarm.New(hyperswarm.SwarmOptions{
			Port:       0,
			Authorizer: pol1.IsAllowed,
		})
		if err != nil {
			t.Fatalf("New s1 failed: %v", err)
		}
		defer s1.Close()

		s1.OnConnection(func(conn net.Conn, peer *hyperswarm.PeerConnection) {
			s1ReceivedConn <- struct{}{}
		})

		// s2 attempts to connect to s1
		_, _ = s2.ConnectDirect("127.0.0.1", s1.Port(), topic)

		select {
		case <-s1ReceivedConn:
			t.Fatalf("s1 unexpectedly accepted connection from blacklisted node")
		case <-time.After(300 * time.Millisecond):
			// Success: s1 dropped blacklisted s2 connection
		}
	})

	// ==========================================
	// Scenario 4: Dynamic Revocation & Eviction
	// ==========================================
	t.Run("DynamicRevocation_Eviction", func(t *testing.T) {
		// Node 1 starts with AllAllowed
		pol1 := policy.New(policy.ModeAllAllowed)

		s1, err := hyperswarm.New(hyperswarm.SwarmOptions{
			Port:       0,
			Authorizer: pol1.IsAllowed,
		})
		if err != nil {
			t.Fatalf("New s1 failed: %v", err)
		}
		defer s1.Close()

		s2, err := hyperswarm.New(hyperswarm.SwarmOptions{Port: 0})
		if err != nil {
			t.Fatalf("New s2 failed: %v", err)
		}
		defer s2.Close()

		var topic [32]byte
		topic[0] = 0x44

		s1Connected := make(chan struct{}, 1)
		s1.OnConnection(func(conn net.Conn, peer *hyperswarm.PeerConnection) {
			s1Connected <- struct{}{}
		})

		_, err = s2.ConnectDirect("127.0.0.1", s1.Port(), topic)
		if err != nil {
			t.Fatalf("ConnectDirect failed: %v", err)
		}

		select {
		case <-s1Connected:
			// Connected initially
		case <-time.After(2 * time.Second):
			t.Fatalf("timeout waiting for initial connection")
		}

		// Dynamically blacklist s2 and evict
		pol1.SetMode(policy.ModeBlacklist)
		pol1.AddBlacklist(s2.KeyPair.Public)

		if err := s1.Disconnect(s2.KeyPair.Public); err != nil {
			t.Fatalf("Disconnect failed: %v", err)
		}

		// Verify connection count is 0
		if len(s1.Connections()) != 0 {
			t.Errorf("expected 0 connections on s1 after eviction, got %d", len(s1.Connections()))
		}
	})
}
