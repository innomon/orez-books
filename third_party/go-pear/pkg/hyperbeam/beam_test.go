package hyperbeam

import (
	"bytes"
	"context"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"go-pear/pkg/secretstream"
)

func TestPassphraseGenerationAndNormalization(t *testing.T) {
	phrase, err := GeneratePassphrase(3)
	if err != nil {
		t.Fatalf("GeneratePassphrase failed: %v", err)
	}

	parts := strings.Split(phrase, "-")
	if len(parts) != 3 {
		t.Errorf("expected 3 words, got %d: %s", len(parts), phrase)
	}

	// Test Normalization
	input := "  Falcon_Sunset.OCEAN  "
	normalized := NormalizePassphrase(input)
	if normalized != "falcon-sunset-ocean" {
		t.Errorf("normalization mismatch: %s", normalized)
	}
}

func TestCryptoDerivation(t *testing.T) {
	topic1 := DeriveTopic("amber-beacon-comet")
	topic2 := DeriveTopic("amber-beacon-comet")
	if topic1 != topic2 {
		t.Errorf("topic derivation non-deterministic")
	}

	diffTopic := DeriveTopic("different-phrase")
	if topic1 == diffTopic {
		t.Errorf("expected different topics for different phrases")
	}

	key1 := DeriveEncryptionKey("amber-beacon-comet")
	key2 := DeriveEncryptionKey("amber-beacon-comet")
	if key1 != key2 {
		t.Errorf("key derivation non-deterministic")
	}
}

func TestDuplexPipeStreaming(t *testing.T) {
	p1, p2 := net.Pipe()

	kp1, err := secretstream.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keypair 1 failed: %v", err)
	}
	kp2, err := secretstream.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keypair 2 failed: %v", err)
	}

	errCh := make(chan error, 2)
	var s1, s2 *secretstream.Conn

	go func() {
		conn, err := secretstream.Upgrade(p1, kp1, true)
		s1 = conn
		errCh <- err
	}()

	go func() {
		conn, err := secretstream.Upgrade(p2, kp2, false)
		s2 = conn
		errCh <- err
	}()

	for i := 0; i < 2; i++ {
		if err := <-errCh; err != nil {
			t.Fatalf("handshake error: %v", err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	msg := "Hello Hyperbeam P2P Tunnel!"
	srcBuf := bytes.NewBufferString(msg)
	dstBuf := &bytes.Buffer{}

	go func() {
		_ = Pipe(ctx, s1, srcBuf, io.Discard)
	}()

	readBuf := make([]byte, len(msg))
	_, err = io.ReadFull(s2, readBuf)
	if err != nil {
		t.Fatalf("read from tunnel failed: %v", err)
	}

	dstBuf.Write(readBuf)
	if dstBuf.String() != msg {
		t.Errorf("tunnel data mismatch: %s", dstBuf.String())
	}
}

func TestBeamSwarmRendezvous(t *testing.T) {
	phrase := "polar-panther-summit"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	serverBeam, err := New(Options{Port: 0})
	if err != nil {
		t.Fatalf("failed to init server beam: %v", err)
	}
	defer serverBeam.Close()

	serverConnCh := make(chan net.Conn, 1)
	serverErrCh := make(chan error, 1)

	go func() {
		conn, err := serverBeam.Listen(ctx, phrase)
		if err != nil {
			serverErrCh <- err
			return
		}
		serverConnCh <- conn
	}()

	// Wait for server swarm to initialize and get its DHT address
	var bootstrapAddr string
	for i := 0; i < 50; i++ {
		bootstrapAddr = serverBeam.DHTAddr()
		if bootstrapAddr != "" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if bootstrapAddr == "" {
		t.Fatalf("timed out waiting for server DHT address")
	}

	clientBeam, err := New(Options{
		Port:      0,
		Bootstrap: []string{bootstrapAddr},
	})
	if err != nil {
		t.Fatalf("failed to init client beam: %v", err)
	}
	defer clientBeam.Close()

	clientConn, err := clientBeam.Connect(ctx, phrase)
	if err != nil {
		t.Fatalf("client connect failed: %v", err)
	}
	defer clientConn.Close()

	var serverConn net.Conn
	select {
	case err := <-serverErrCh:
		t.Fatalf("server listen error: %v", err)
	case serverConn = <-serverConnCh:
		defer serverConn.Close()
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for server connection")
	}

	// Send message through beam tunnel
	testMsg := "Beam Tunnel Connected!"
	go func() {
		_, _ = clientConn.Write([]byte(testMsg))
	}()

	buf := make([]byte, len(testMsg))
	_, err = io.ReadFull(serverConn, buf)
	if err != nil {
		t.Fatalf("failed to read message on server: %v", err)
	}
	if string(buf) != testMsg {
		t.Errorf("received message mismatch: %s", string(buf))
	}
}

func TestBeamPSKAuthenticationMismatch(t *testing.T) {
	p1, p2 := net.Pipe()
	defer p1.Close()
	defer p2.Close()

	kp1, _ := secretstream.GenerateKeyPair()
	kp2, _ := secretstream.GenerateKeyPair()

	psk1 := DeriveEncryptionKey("apple-banana-cherry")
	psk2 := DeriveEncryptionKey("orange-grape-lemon")

	errCh := make(chan error, 2)

	go func() {
		_, err := secretstream.UpgradeWithPSK(p1, kp1, true, psk1)
		errCh <- err
	}()

	go func() {
		_, err := secretstream.UpgradeWithPSK(p2, kp2, false, psk2)
		errCh <- err
	}()

	var errCount int
	for i := 0; i < 2; i++ {
		err := <-errCh
		if err != nil {
			errCount++
		}
	}

	if errCount == 0 {
		t.Fatalf("expected handshake to fail due to mismatched PSKs, but both succeeded")
	}
}
