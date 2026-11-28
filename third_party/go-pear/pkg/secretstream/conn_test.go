package secretstream

import (
	"bytes"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

func TestKeyPairGeneration(t *testing.T) {
	kp1, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}
	kp2, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}
	if kp1.Public == kp2.Public || kp1.Private == kp2.Private {
		t.Errorf("expected distinct key pairs")
	}
}

func TestCipherState(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}

	csEnc, err := NewCipherState(key)
	if err != nil {
		t.Fatalf("NewCipherState failed: %v", err)
	}
	csDec, err := NewCipherState(key)
	if err != nil {
		t.Fatalf("NewCipherState failed: %v", err)
	}

	plaintext := []byte("secret message to encrypt")
	ad := []byte("authenticated data")

	ciphertext := csEnc.EncryptWithAd(ad, plaintext)
	decrypted, err := csDec.DecryptWithAd(ad, ciphertext)
	if err != nil {
		t.Fatalf("DecryptWithAd failed: %v", err)
	}
	if !bytes.Equal(plaintext, decrypted) {
		t.Errorf("expected %q, got %q", plaintext, decrypted)
	}

	// Tampered AD
	_, err = csDec.DecryptWithAd([]byte("wrong ad"), ciphertext)
	if err == nil {
		t.Errorf("expected decryption to fail with mismatched AD")
	}
}

func TestNoiseLoopbackConnection(t *testing.T) {
	clientPipe, serverPipe := net.Pipe()

	clientStatic, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair client failed: %v", err)
	}
	serverStatic, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair server failed: %v", err)
	}

	var clientConn, serverConn *Conn
	var clientErr, serverErr error
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		clientConn, clientErr = Upgrade(clientPipe, clientStatic, true)
	}()
	go func() {
		defer wg.Done()
		serverConn, serverErr = Upgrade(serverPipe, serverStatic, false)
	}()

	wg.Wait()

	if clientErr != nil {
		t.Fatalf("client Upgrade failed: %v", clientErr)
	}
	if serverErr != nil {
		t.Fatalf("server Upgrade failed: %v", serverErr)
	}
	defer clientConn.Close()
	defer serverConn.Close()

	// Verify static keys
	if clientConn.RemotePublicKey() != serverStatic.Public {
		t.Errorf("client did not receive correct server static public key")
	}
	if clientConn.LocalPublicKey() != clientStatic.Public {
		t.Errorf("client local public key mismatch")
	}
	if serverConn.RemotePublicKey() != clientStatic.Public {
		t.Errorf("server did not receive correct client static public key")
	}

	// Address and deadline methods
	_ = clientConn.LocalAddr()
	_ = clientConn.RemoteAddr()
	_ = clientConn.SetDeadline(time.Now().Add(time.Hour))
	_ = clientConn.SetReadDeadline(time.Now().Add(time.Hour))
	_ = clientConn.SetWriteDeadline(time.Now().Add(time.Hour))

	// Test Bidirectional Transmission
	clientMsg := []byte("Hello secure server!")
	go func() {
		_, _ = clientConn.Write(clientMsg)
	}()

	recvBuf := make([]byte, 1024)
	n, err := serverConn.Read(recvBuf)
	if err != nil {
		t.Fatalf("server Read failed: %v", err)
	}
	if !bytes.Equal(recvBuf[:n], clientMsg) {
		t.Errorf("expected %q, got %q", clientMsg, recvBuf[:n])
	}

	serverMsg := []byte("Hello secure client from server!")
	go func() {
		_, _ = serverConn.Write(serverMsg)
	}()

	n, err = clientConn.Read(recvBuf)
	if err != nil {
		t.Fatalf("client Read failed: %v", err)
	}
	if !bytes.Equal(recvBuf[:n], serverMsg) {
		t.Errorf("expected %q, got %q", serverMsg, recvBuf[:n])
	}
}

func TestLargeDataStreaming(t *testing.T) {
	clientPipe, serverPipe := net.Pipe()
	var wg sync.WaitGroup

	var clientConn, serverConn *Conn
	wg.Add(2)
	go func() {
		defer wg.Done()
		clientConn, _ = Upgrade(clientPipe, nil, true)
	}()
	go func() {
		defer wg.Done()
		serverConn, _ = Upgrade(serverPipe, nil, false)
	}()
	wg.Wait()

	defer clientConn.Close()
	defer serverConn.Close()

	// Send 128KB (exceeds single frame size)
	largeData := make([]byte, 128*1024)
	for i := range largeData {
		largeData[i] = byte(i % 256)
	}

	go func() {
		_, _ = clientConn.Write(largeData)
	}()

	received := make([]byte, len(largeData))
	_, err := io.ReadFull(serverConn, received)
	if err != nil {
		t.Fatalf("io.ReadFull failed: %v", err)
	}
	if !bytes.Equal(largeData, received) {
		t.Errorf("large stream content mismatch")
	}
}

func TestStalledHandshakeTimeout(t *testing.T) {
	clientPipe, serverPipe := net.Pipe()
	defer serverPipe.Close()

	// Server does not complete handshake; peer client times out
	timeout := 50 * time.Millisecond
	start := time.Now()
	_, err := UpgradeWithTimeout(clientPipe, nil, true, timeout)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatalf("expected error from stalled handshake, got nil")
	}
	if elapsed < 35*time.Millisecond || elapsed > 500*time.Millisecond {
		t.Errorf("expected handshake to time out around %v, took %v", timeout, elapsed)
	}
}
