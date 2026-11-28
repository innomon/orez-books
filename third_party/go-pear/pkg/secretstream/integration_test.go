package secretstream_test

import (
	"bytes"
	"net"
	"sync"
	"testing"
	"time"

	"go-pear/pkg/protomux"
	"go-pear/pkg/secretstream"
)

func TestEndToEndTCPSecretStreamWithProtomux(t *testing.T) {
	// 1. Start TCP listener
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen on TCP: %v", err)
	}
	defer listener.Close()

	serverStatic, err := secretstream.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair server failed: %v", err)
	}
	clientStatic, err := secretstream.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair client failed: %v", err)
	}

	var serverMux, clientMux *protomux.Multiplexer
	var wg sync.WaitGroup

	serverReceived := make(chan []byte, 10)
	clientReceived := make(chan []byte, 10)

	// Server accept goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		rawConn, err := listener.Accept()
		if err != nil {
			return
		}
		secConn, err := secretstream.Upgrade(rawConn, serverStatic, false)
		if err != nil {
			t.Errorf("server upgrade failed: %v", err)
			return
		}
		serverMux = protomux.NewMultiplexer(secConn)
		_, _ = serverMux.OpenChannelWithID(1, "hypercore", func(typeID uint64, payload []byte) error {
			serverReceived <- payload
			return nil
		})
	}()

	// Client connect
	rawClient, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("failed to dial TCP server: %v", err)
	}
	secClient, err := secretstream.Upgrade(rawClient, clientStatic, true)
	if err != nil {
		t.Fatalf("client upgrade failed: %v", err)
	}
	clientMux = protomux.NewMultiplexer(secClient)

	clientCh, err := clientMux.OpenChannel("hypercore", func(typeID uint64, payload []byte) error {
		clientReceived <- payload
		return nil
	})
	if err != nil {
		t.Fatalf("OpenChannel client failed: %v", err)
	}

	wg.Wait()
	defer serverMux.Close()
	defer clientMux.Close()

	// 2. Client sends message to Server over Protomux through SecretStream TCP
	testMsg := []byte("p2p hypercore block chunk encrypted payload")
	if err := clientCh.SendMessage(42, testMsg); err != nil {
		t.Fatalf("SendMessage failed: %v", err)
	}

	select {
	case rec := <-serverReceived:
		if !bytes.Equal(rec, testMsg) {
			t.Errorf("expected %q, got %q", testMsg, rec)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for message on server")
	}
}
