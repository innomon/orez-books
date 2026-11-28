package hyperdht

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"

	"go-pear/pkg/compactenc"
)

func TestRoutingTableDistanceAndBuckets(t *testing.T) {
	var idA, idB, idC [32]byte
	idA[0] = 0x01
	idB[0] = 0x02
	idC[0] = 0x03

	distAB := Distance(idA, idB)
	if distAB[0] != 0x03 {
		t.Fatalf("expected XOR distance 0x03, got %x", distAB[0])
	}

	idx := BucketIndex(idA, idB)
	if idx < 0 || idx >= 256 {
		t.Fatalf("invalid bucket index %d", idx)
	}

	rt := NewRoutingTable(idA)
	pB := &PeerEndpoint{ID: idB, Addr: &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 9001}}
	pC := &PeerEndpoint{ID: idC, Addr: &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 9002}}

	if !rt.Add(pB) {
		t.Fatalf("Add(pB) failed")
	}
	if !rt.Add(pC) {
		t.Fatalf("Add(pC) failed")
	}
	if rt.Size() != 2 {
		t.Fatalf("expected size 2, got %d", rt.Size())
	}

	closest := rt.Closest(idB, 1)
	if len(closest) != 1 || closest[0].ID != idB {
		t.Fatalf("expected closest to be idB, got %v", closest)
	}

	rt.Remove(idB)
	if rt.Size() != 1 {
		t.Fatalf("expected size 1 after remove, got %d", rt.Size())
	}
}

func TestRPCMessageEncoding(t *testing.T) {
	msg := RPCMessage{
		TID:      123,
		Type:     TypeAnnounce,
		Flags:    RPCFlagResponse,
		SenderID: [32]byte{0xaa, 0xbb},
		Target:   [32]byte{0xcc, 0xdd},
		Port:     8080,
		Peers: []PeerInfo{
			{
				ID:        [32]byte{0x11},
				IP:        net.ParseIP("192.168.1.10").To4(),
				Port:      5000,
				PublicKey: [32]byte{0x22},
			},
		},
		ErrorMsg: "none",
	}

	sz := PreencodeRPCMessage(msg)
	st := compactenc.NewAllocatedState(sz)
	if err := EncodeRPCMessage(st, msg); err != nil {
		t.Fatalf("EncodeRPCMessage failed: %v", err)
	}

	decSt := compactenc.NewState(st.Bytes())
	decMsg, err := DecodeRPCMessage(decSt)
	if err != nil {
		t.Fatalf("DecodeRPCMessage failed: %v", err)
	}

	if decMsg.TID != msg.TID || decMsg.Type != msg.Type || decMsg.Port != msg.Port {
		t.Fatalf("RPC header mismatch: %+v vs %+v", decMsg, msg)
	}
	if len(decMsg.Peers) != 1 || !bytes.Equal(decMsg.Peers[0].IP, msg.Peers[0].IP) {
		t.Fatalf("Peers mismatch: %+v", decMsg.Peers)
	}
}

func TestDHTLoopbackPingAnnounceLookup(t *testing.T) {
	// Node 1 (Bootstrap)
	dht1, err := NewDHT(Config{Port: 0})
	if err != nil {
		t.Fatalf("NewDHT(1) failed: %v", err)
	}
	defer dht1.Close()

	// Node 2 (Peer)
	dht2, err := NewDHT(Config{
		Port:      0,
		Bootstrap: []string{dht1.Addr().String()},
	})
	if err != nil {
		t.Fatalf("NewDHT(2) failed: %v", err)
	}
	defer dht2.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Node 2 pings Node 1
	if err := dht2.Ping(ctx, dht1.Addr()); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}

	// Node 2 announces topic
	topic := [32]byte{0x55, 0xaa, 0xff}
	if err := dht2.Announce(ctx, topic, 4242); err != nil {
		t.Fatalf("Announce failed: %v", err)
	}

	// Node 1 looks up topic
	peers, err := dht1.Lookup(ctx, topic)
	if err != nil {
		t.Fatalf("Lookup failed: %v", err)
	}
	if len(peers) == 0 {
		t.Fatalf("expected to find at least 1 peer for topic")
	}
	if peers[0].ID != dht2.ID {
		t.Fatalf("expected peer ID %x, got %x", dht2.ID, peers[0].ID)
	}
}

func TestRPCMessageOversizedNumPeersDoesNotPanic(t *testing.T) {
	testCases := []struct {
		name     string
		numPeers uint64
	}{
		{"Exceeds128", 129},
		{"Thousands", 5000},
		{"MaxInt32", 1 << 31},
		{"HugeUint64", 0xffffffffffff},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			msg := RPCMessage{
				TID:      999,
				Type:     TypeLookup,
				Flags:    RPCFlagResponse,
				SenderID: [32]byte{0x01},
				Target:   [32]byte{0x02},
			}
			sz := PreencodeRPCMessage(msg) + compactenc.PreencodeUint(tc.numPeers)
			st := compactenc.NewAllocatedState(sz)
			_ = compactenc.EncodeUint(st, msg.TID)
			_ = compactenc.EncodeUint(st, msg.Type)
			_ = compactenc.EncodeUint(st, msg.Flags)
			_ = compactenc.EncodeFixed32(st, msg.SenderID)
			_ = compactenc.EncodeFixed32(st, msg.Target)
			_ = compactenc.EncodeUint(st, msg.Port)
			_ = compactenc.EncodeString(st, msg.ErrorMsg)
			_ = compactenc.EncodeUint(st, tc.numPeers)

			// Attempt decoding - must NOT panic and must return error
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("DecodeRPCMessage panicked on numPeers=%d: %v", tc.numPeers, r)
				}
			}()

			decSt := compactenc.NewState(st.Bytes())
			_, err := DecodeRPCMessage(decSt)
			if err == nil {
				t.Fatalf("expected error on oversized numPeers=%d, but got nil", tc.numPeers)
			}
		})
	}
}
