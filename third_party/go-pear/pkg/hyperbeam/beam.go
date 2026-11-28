package hyperbeam

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"go-pear/pkg/hyperswarm"
	"go-pear/pkg/secretstream"
)

// DefaultTimeout is the default rendezvous timeout.
const DefaultTimeout = 30 * time.Second

var (
	ErrTimeout       = errors.New("hyperbeam: connection timed out waiting for peer")
	ErrPassphraseReq = errors.New("hyperbeam: passphrase is required")
)

// Options configures a Hyperbeam instance.
type Options struct {
	Port      int
	Timeout   time.Duration
	Bootstrap []string
}

// Beam manages an ephemeral P2P streaming tunnel over Hyperswarm and SecretStream.
type Beam struct {
	mu        sync.Mutex
	swarm     *hyperswarm.Swarm
	keyPair   *secretstream.KeyPair
	port      int
	timeout   time.Duration
	bootstrap []string
	closed    bool
}

// New creates a new Beam coordinator.
func New(opts ...Options) (*Beam, error) {
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}

	timeout := opt.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	kp, err := secretstream.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate beam keypair: %w", err)
	}

	return &Beam{
		keyPair:   kp,
		port:      opt.Port,
		timeout:   timeout,
		bootstrap: opt.Bootstrap,
	}, nil
}

// DHTAddr returns the UDP address of the underlying DHT node if running.
func (b *Beam) DHTAddr() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.swarm != nil && b.swarm.DHT() != nil {
		return b.swarm.DHT().Addr().String()
	}
	return ""
}

// Listen announces a beam passphrase topic on Hyperswarm and waits for a peer to connect.
func (b *Beam) Listen(ctx context.Context, passphrase string) (net.Conn, error) {
	norm := NormalizePassphrase(passphrase)
	if norm == "" {
		return nil, ErrPassphraseReq
	}

	topic := DeriveTopic(norm)

	swarm, err := hyperswarm.New(hyperswarm.SwarmOptions{
		Port:      b.port,
		Bootstrap: b.bootstrap,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to start hyperswarm: %w", err)
	}

	b.mu.Lock()
	b.swarm = swarm
	b.mu.Unlock()

	connCh := make(chan net.Conn, 1)
	errCh := make(chan error, 1)

	psk := DeriveEncryptionKey(norm)
	var once sync.Once
	swarm.OnConnection(func(rawConn net.Conn, peer *hyperswarm.PeerConnection) {
		once.Do(func() {
			secConn, err := secretstream.UpgradeWithPSK(rawConn, b.keyPair, false, psk)
			if err != nil {
				errCh <- fmt.Errorf("handshake failed: %w", err)
				return
			}
			connCh <- secConn
		})
	})

	if _, err := swarm.Join(topic, hyperswarm.DiscoveryOptions{Server: true, Client: false}); err != nil {
		swarm.Close()
		return nil, fmt.Errorf("failed to join topic: %w", err)
	}
	_ = swarm.Flush()

	timeoutCtx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()

	select {
	case <-timeoutCtx.Done():
		swarm.Close()
		if errors.Is(timeoutCtx.Err(), context.DeadlineExceeded) {
			return nil, ErrTimeout
		}
		return nil, timeoutCtx.Err()
	case err := <-errCh:
		swarm.Close()
		return nil, err
	case conn := <-connCh:
		return conn, nil
	}
}

// Connect connects to an active beam topic advertised by a listening peer.
func (b *Beam) Connect(ctx context.Context, passphrase string) (net.Conn, error) {
	norm := NormalizePassphrase(passphrase)
	if norm == "" {
		return nil, ErrPassphraseReq
	}

	topic := DeriveTopic(norm)
	psk := DeriveEncryptionKey(norm)

	swarm, err := hyperswarm.New(hyperswarm.SwarmOptions{
		Port:      b.port,
		Bootstrap: b.bootstrap,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to start hyperswarm: %w", err)
	}

	b.mu.Lock()
	b.swarm = swarm
	b.mu.Unlock()

	connCh := make(chan net.Conn, 1)
	errCh := make(chan error, 1)

	var once sync.Once
	swarm.OnConnection(func(rawConn net.Conn, peer *hyperswarm.PeerConnection) {
		once.Do(func() {
			secConn, err := secretstream.UpgradeWithPSK(rawConn, b.keyPair, true, psk)
			if err != nil {
				errCh <- fmt.Errorf("handshake failed: %w", err)
				return
			}
			connCh <- secConn
		})
	})

	if _, err := swarm.Join(topic, hyperswarm.DiscoveryOptions{Server: false, Client: true}); err != nil {
		swarm.Close()
		return nil, fmt.Errorf("failed to join topic: %w", err)
	}
	_ = swarm.Flush()

	timeoutCtx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()

	select {
	case <-timeoutCtx.Done():
		swarm.Close()
		if errors.Is(timeoutCtx.Err(), context.DeadlineExceeded) {
			return nil, ErrTimeout
		}
		return nil, timeoutCtx.Err()
	case err := <-errCh:
		swarm.Close()
		return nil, err
	case conn := <-connCh:
		return conn, nil
	}
}

// Pipe pumps data bidirectionally between the connection and the provided reader/writer streams.
func Pipe(ctx context.Context, conn net.Conn, r io.Reader, w io.Writer) error {
	defer conn.Close()

	var wg sync.WaitGroup
	errCh := make(chan error, 2)

	// Inbound: conn -> w
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := io.Copy(w, conn)
		if errors.Is(err, net.ErrClosed) || errors.Is(err, io.EOF) {
			err = nil
		}
		if err != nil {
			errCh <- err
		}
	}()

	// Outbound: r -> conn
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := io.Copy(conn, r)
		if errors.Is(err, net.ErrClosed) || errors.Is(err, io.EOF) {
			err = nil
		}
		if tc, ok := conn.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
		if err != nil {
			errCh <- err
		}
	}()

	doneCh := make(chan struct{})
	go func() {
		wg.Wait()
		close(doneCh)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		return err
	case <-doneCh:
		return nil
	}
}

// Close closes the underlying Hyperswarm instance.
func (b *Beam) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil
	}
	b.closed = true
	if b.swarm != nil {
		return b.swarm.Close()
	}
	return nil
}
