package hyperswarm

import (
	"bytes"
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"go-pear/pkg/hypercore"
	"go-pear/pkg/protomux"
)

func TestSwarmHypercoreReplicationOverTopic(t *testing.T) {
	// Keypair for Hypercore
	kp, err := hypercore.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	core1 := hypercore.New(kp, nil)
	core2 := hypercore.New(kp, nil)

	data0 := []byte("Swarmed block 0: Pear P2P runtime")
	data1 := []byte("Swarmed block 1: HyperDHT topic discovery")
	data2 := []byte("Swarmed block 2: Protomux channel multiplexing")

	_, _ = core1.Append(data0)
	_, _ = core1.Append(data1)
	_, _ = core1.Append(data2)

	topic := core1.DiscoveryKey

	// Swarm 1 (Seeder)
	s1, err := New(SwarmOptions{Port: 0})
	if err != nil {
		t.Fatalf("New s1 failed: %v", err)
	}
	defer s1.Close()

	// Swarm 2 (Leecher / Client)
	s2, err := New(SwarmOptions{
		Port:      0,
		Bootstrap: []string{s1.DHT().Addr().String()},
	})
	if err != nil {
		t.Fatalf("New s2 failed: %v", err)
	}
	defer s2.Close()

	var handshakeHash [32]byte
	handshakeHash[0] = 0x77

	var wg sync.WaitGroup
	wg.Add(1)

	var peer2 *hypercore.ReplicatorPeer

	s1.OnConnection(func(conn net.Conn, peer *PeerConnection) {
		mux := protomux.NewMultiplexer(conn)
		_, _ = core1.AttachReplicator(mux, peer.IsInitiator, handshakeHash)
	})

	s2.OnConnection(func(conn net.Conn, peer *PeerConnection) {
		mux := protomux.NewMultiplexer(conn)
		p, err := core2.AttachReplicator(mux, peer.IsInitiator, handshakeHash)
		if err == nil {
			peer2 = p
			wg.Done()
		}
	})

	// Join swarms
	_, _ = s1.Join(topic, DiscoveryOptions{Server: true, Client: false})
	_, _ = s2.Join(topic, DiscoveryOptions{Server: false, Client: true})

	_ = s1.Flush()
	_ = s2.Flush()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Connected
	case <-time.After(5 * time.Second):
		t.Fatalf("timeout waiting for swarm replication connection")
	}

	time.Sleep(50 * time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Request blocks from peer2 -> core1
	b0, err := peer2.RequestBlock(ctx, 0)
	if err != nil {
		t.Fatalf("RequestBlock(0) failed: %v", err)
	}
	if !bytes.Equal(b0, data0) {
		t.Errorf("block 0 mismatch: %s vs %s", b0, data0)
	}

	b1, err := peer2.RequestBlock(ctx, 1)
	if err != nil {
		t.Fatalf("RequestBlock(1) failed: %v", err)
	}
	if !bytes.Equal(b1, data1) {
		t.Errorf("block 1 mismatch: %s vs %s", b1, data1)
	}

	b2, err := peer2.RequestBlock(ctx, 2)
	if err != nil {
		t.Fatalf("RequestBlock(2) failed: %v", err)
	}
	if !bytes.Equal(b2, data2) {
		t.Errorf("block 2 mismatch: %s vs %s", b2, data2)
	}

	if !core2.Bitfield.Get(0) || !core2.Bitfield.Get(1) || !core2.Bitfield.Get(2) {
		t.Fatalf("expected core2 to have all 3 blocks verified in bitfield")
	}
}
