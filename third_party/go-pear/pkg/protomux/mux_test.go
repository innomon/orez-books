package protomux

import (
	"bytes"
	"net"
	"sync"
	"testing"
	"time"

	"go-pear/pkg/compactenc"
)

func TestProtomuxMultiChannelMessaging(t *testing.T) {
	c1, c2 := net.Pipe()

	mux1 := NewMultiplexer(c1)
	mux2 := NewMultiplexer(c2)
	defer mux1.Close()
	defer mux2.Close()

	var ch1Received, ch2Received [][]byte
	var mu sync.Mutex

	// Open channels on mux2 with explicit IDs matching mux1
	_, err := mux2.OpenChannelWithID(1, "hypercore", func(typeID uint64, payload []byte) error {
		mu.Lock()
		ch1Received = append(ch1Received, payload)
		mu.Unlock()
		return nil
	})
	if err != nil {
		t.Fatalf("OpenChannelWithID(1) failed: %v", err)
	}

	_, err = mux2.OpenChannelWithID(2, "hyperdrive", func(typeID uint64, payload []byte) error {
		mu.Lock()
		ch2Received = append(ch2Received, payload)
		mu.Unlock()
		return nil
	})
	if err != nil {
		t.Fatalf("OpenChannelWithID(2) failed: %v", err)
	}

	// Open channels on mux1
	ch1, err := mux1.OpenChannel("hypercore", nil)
	if err != nil {
		t.Fatalf("OpenChannel hypercore failed: %v", err)
	}
	ch2, err := mux1.OpenChannel("hyperdrive", nil)
	if err != nil {
		t.Fatalf("OpenChannel hyperdrive failed: %v", err)
	}

	// Verify IDs
	if ch1.ID() != 1 || ch2.ID() != 2 {
		t.Errorf("expected IDs 1 and 2, got %d and %d", ch1.ID(), ch2.ID())
	}
	if ch1.Protocol() != "hypercore" {
		t.Errorf("expected protocol hypercore, got %s", ch1.Protocol())
	}

	// Send messages on channel 1
	msg1 := []byte("hypercore block data")
	if err := ch1.SendMessage(0, msg1); err != nil {
		t.Fatalf("SendMessage ch1 failed: %v", err)
	}

	// Send messages on channel 2
	msg2 := []byte("hyperdrive file metadata")
	if err := ch2.SendMessage(1, msg2); err != nil {
		t.Fatalf("SendMessage ch2 failed: %v", err)
	}

	// Allow reader loop to dispatch
	time.Sleep(50 * time.Millisecond)

	mu.Lock()
	if len(ch1Received) != 1 || !bytes.Equal(ch1Received[0], msg1) {
		t.Errorf("channel 1 message delivery failed: %v", ch1Received)
	}
	if len(ch2Received) != 1 || !bytes.Equal(ch2Received[0], msg2) {
		t.Errorf("channel 2 message delivery failed: %v", ch2Received)
	}
	mu.Unlock()
}

func TestChannelCloseAndLifecycle(t *testing.T) {
	c1, c2 := net.Pipe()

	mux1 := NewMultiplexer(c1)
	mux2 := NewMultiplexer(c2)
	defer mux1.Close()
	defer mux2.Close()

	closedCalled := false
	ch, err := mux1.OpenChannel("test", nil)
	if err != nil {
		t.Fatalf("OpenChannel failed: %v", err)
	}
	ch.SetCloseHandler(func() error {
		closedCalled = true
		return nil
	})

	if err := ch.Close(); err != nil {
		t.Fatalf("ch.Close() failed: %v", err)
	}
	if !closedCalled {
		t.Errorf("expected close handler to be called")
	}

	// Sending on closed channel must fail
	err = ch.SendMessage(0, []byte("data"))
	if err != ErrChannelClosed {
		t.Errorf("expected ErrChannelClosed, got %v", err)
	}

	// Dynamic SetMessageHandler
	ch2, _ := mux1.OpenChannel("dyn", nil)
	ch2.SetMessageHandler(func(typeID uint64, payload []byte) error {
		return nil
	})

	// Closed mux error checks
	mux1.Close()
	_, err = mux1.OpenChannel("fail", nil)
	if err != ErrMultiplexerClosed {
		t.Errorf("expected ErrMultiplexerClosed, got %v", err)
	}
	_, err = mux1.OpenChannelWithID(99, "fail", nil)
	if err != ErrMultiplexerClosed {
		t.Errorf("expected ErrMultiplexerClosed, got %v", err)
	}
}

func TestDuplicateChannelID(t *testing.T) {
	c1, c2 := net.Pipe()
	mux := NewMultiplexer(c1)
	defer mux.Close()
	defer c2.Close()

	_, err := mux.OpenChannelWithID(1, "p1", nil)
	if err != nil {
		t.Fatalf("first open failed: %v", err)
	}
	_, err = mux.OpenChannelWithID(1, "p2", nil)
	if err == nil {
		t.Errorf("expected error registering duplicate channel ID")
	}
}

func TestOversizedFrameClosesMultiplexer(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c2.Close()

	mux := NewMultiplexer(c1)
	defer mux.Close()

	// Send an oversized frame header: 10 MiB (exceeding MaxFrameSize 4 MiB)
	st := compactenc.NewAllocatedState(9)
	_ = compactenc.EncodeUint(st, 10*1024*1024)

	_, err := c2.Write(st.Bytes())
	if err != nil {
		t.Fatalf("failed to write header: %v", err)
	}

	// Mux readLoop should encounter oversized frame and close connection
	select {
	case <-mux.doneChan:
		// Succeeded in closing
	case <-time.After(1 * time.Second):
		t.Fatalf("expected multiplexer to close within 1s on oversized frame")
	}
}

func TestChannelNegotiationDynamicPairing(t *testing.T) {
	c1, c2 := net.Pipe()

	mux1 := NewMultiplexer(c1)
	mux2 := NewMultiplexer(c2)
	defer mux1.Close()
	defer mux2.Close()

	// Peer 1 opens channel with dynamic ID (id = 1)
	receivedOn2 := make(chan []byte, 1)
	// Peer 2 opens channel with explicit ID (id = 42)
	ch2, err := mux2.OpenChannelWithID(42, "chat/v1", func(typeID uint64, payload []byte) error {
		receivedOn2 <- payload
		return nil
	})
	if err != nil {
		t.Fatalf("mux2 OpenChannelWithID failed: %v", err)
	}

	receivedOn1 := make(chan []byte, 1)
	ch1, err := mux1.OpenChannel("chat/v1", func(typeID uint64, payload []byte) error {
		receivedOn1 <- payload
		return nil
	})
	if err != nil {
		t.Fatalf("mux1 OpenChannel failed: %v", err)
	}

	// Allow negotiation frames (Channel 0 TypeOpen) to exchange
	time.Sleep(50 * time.Millisecond)

	// Send message from ch1 -> ch2
	msg1 := []byte("hello from peer 1")
	if err := ch1.SendMessage(0, msg1); err != nil {
		t.Fatalf("ch1 SendMessage failed: %v", err)
	}

	select {
	case rec := <-receivedOn2:
		if !bytes.Equal(rec, msg1) {
			t.Fatalf("expected %s, got %s", msg1, rec)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for message on ch2")
	}

	// Send message from ch2 -> ch1
	msg2 := []byte("hello from peer 2")
	if err := ch2.SendMessage(0, msg2); err != nil {
		t.Fatalf("ch2 SendMessage failed: %v", err)
	}

	select {
	case rec := <-receivedOn1:
		if !bytes.Equal(rec, msg2) {
			t.Fatalf("expected %s, got %s", msg2, rec)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for message on ch1")
	}
}
