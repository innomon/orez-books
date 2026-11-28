package hyperswarm

import (
	"bytes"
	"net"
	"sync"
	"testing"
	"time"
)

func TestSwarmLoopbackDiscoveryAndConnection(t *testing.T) {
	// Swarm 1 (Server / Seed)
	s1, err := New(SwarmOptions{Port: 0})
	if err != nil {
		t.Fatalf("New swarm 1 failed: %v", err)
	}
	defer s1.Close()

	// Swarm 2 (Client / Peer) connecting via s1 DHT bootstrap
	s2, err := New(SwarmOptions{
		Port:      0,
		Bootstrap: []string{s1.DHT().Addr().String()},
	})
	if err != nil {
		t.Fatalf("New swarm 2 failed: %v", err)
	}
	defer s2.Close()

	topic := [32]byte{0xde, 0xad, 0xbe, 0xef, 0x11, 0x22, 0x33, 0x44}

	var wg sync.WaitGroup
	wg.Add(2)

	var s1ReceivedData, s2ReceivedData []byte

	s1.OnConnection(func(conn net.Conn, peer *PeerConnection) {
		defer wg.Done()
		_, _ = conn.Write([]byte("hello from swarm 1"))
		buf := make([]byte, 18)
		_, _ = conn.Read(buf)
		s1ReceivedData = buf
	})

	s2.OnConnection(func(conn net.Conn, peer *PeerConnection) {
		defer wg.Done()
		buf := make([]byte, 18)
		_, _ = conn.Read(buf)
		s2ReceivedData = buf
		_, _ = conn.Write([]byte("hello from swarm 2"))
	})

	// Swarm 1 joins as server
	_, err = s1.Join(topic, DiscoveryOptions{Server: true, Client: false})
	if err != nil {
		t.Fatalf("s1 Join failed: %v", err)
	}

	// Swarm 2 joins as client
	_, err = s2.Join(topic, DiscoveryOptions{Server: false, Client: true})
	if err != nil {
		t.Fatalf("s2 Join failed: %v", err)
	}

	// Trigger flush
	_ = s1.Flush()
	_ = s2.Flush()

	c := make(chan struct{})
	go func() {
		wg.Wait()
		close(c)
	}()

	select {
	case <-c:
		// Success
	case <-time.After(5 * time.Second):
		t.Fatalf("timeout waiting for swarm connection")
	}

	if !bytes.Equal(s1ReceivedData, []byte("hello from swarm 2")) {
		t.Errorf("s1 received unexpected data: %s", s1ReceivedData)
	}
	if !bytes.Equal(s2ReceivedData, []byte("hello from swarm 1")) {
		t.Errorf("s2 received unexpected data: %s", s2ReceivedData)
	}

	// Test Leave
	_ = s1.Leave(topic)
	_ = s2.Leave(topic)
}

func TestRetryTimer(t *testing.T) {
	rt := NewRetryTimer()
	var peerID [32]byte
	peerID[0] = 0x42

	d1 := rt.NextDelay(peerID)
	d2 := rt.NextDelay(peerID)

	if d2 <= d1/2 {
		t.Errorf("expected backoff to increase, got %v then %v", d1, d2)
	}

	rt.Reset(peerID)
	dReset := rt.NextDelay(peerID)
	if dReset > d2 {
		t.Errorf("expected reset backoff, got %v", dReset)
	}
}

func TestSwarmAuthorizer_InboundBlockAndDisconnect(t *testing.T) {
	// Swarm 1 (Server) with an Authorizer that blocks swarm 2's key
	var s2PK [32]byte

	s1, err := New(SwarmOptions{
		Port: 0,
		Authorizer: func(remotePK [32]byte) bool {
			if remotePK == s2PK {
				return false // Reject s2
			}
			return true
		},
	})
	if err != nil {
		t.Fatalf("New s1 failed: %v", err)
	}
	defer s1.Close()

	// Swarm 2 (Client)
	s2, err := New(SwarmOptions{Port: 0})
	if err != nil {
		t.Fatalf("New s2 failed: %v", err)
	}
	defer s2.Close()

	s2PK = s2.KeyPair.Public

	// Swarm 3 (Allowed Client)
	s3, err := New(SwarmOptions{Port: 0})
	if err != nil {
		t.Fatalf("New s3 failed: %v", err)
	}
	defer s3.Close()

	s1Connected := make(chan [32]byte, 5)
	s1.OnConnection(func(conn net.Conn, peer *PeerConnection) {
		s1Connected <- peer.RemotePublicKey
	})

	var topic [32]byte
	topic[0] = 0x99

	// Direct connect s2 (blocked) -> s1
	_, err = s2.ConnectDirect("127.0.0.1", s1.Port(), topic)
	// Direct connection may register on s2's end or fail when s1 drops it,
	// but s1 MUST NOT accept or dispatch it!
	select {
	case pk := <-s1Connected:
		if pk == s2PK {
			t.Fatalf("s1 unexpectedly accepted connection from blocked s2")
		}
	case <-time.After(200 * time.Millisecond):
		// Expected: s1 dropped s2
	}

	// Direct connect s3 (allowed) -> s1
	_, err = s3.ConnectDirect("127.0.0.1", s1.Port(), topic)
	if err != nil {
		t.Fatalf("s3 direct connect failed: %v", err)
	}

	select {
	case pk := <-s1Connected:
		if pk != s3.KeyPair.Public {
			t.Fatalf("expected s3 public key, got %v", pk)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timeout waiting for s3 connection to s1")
	}

	// Test Disconnect
	if err := s1.Disconnect(s3.KeyPair.Public); err != nil {
		t.Fatalf("Disconnect failed: %v", err)
	}

	if s1.connections.Size() != 0 {
		t.Errorf("expected 0 active connections after disconnect, got %d", s1.connections.Size())
	}
}

func TestSwarmAuthorizer_OutboundDirectBlock(t *testing.T) {
	targetPK := [32]byte{0x77}
	s, err := New(SwarmOptions{
		Port: 0,
		Authorizer: func(remotePK [32]byte) bool {
			return remotePK != targetPK
		},
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer s.Close()

	// Direct connect with outbound block
	sTarget, err := New(SwarmOptions{Port: 0})
	if err != nil {
		t.Fatalf("New target failed: %v", err)
	}
	defer sTarget.Close()

	// Update authorizer to block sTarget
	s.SetAuthorizer(func(remotePK [32]byte) bool {
		return remotePK != sTarget.KeyPair.Public
	})

	var topic [32]byte
	_, err = s.ConnectDirect("127.0.0.1", sTarget.Port(), topic)
	if err == nil {
		t.Fatalf("expected ConnectDirect to fail when outbound authorizer blocks remote key")
	}
}
