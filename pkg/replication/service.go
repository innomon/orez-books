package replication

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"orez-books/pkg/config"
	"orez-books/pkg/database"
	p2pconfig "sqlite-p2p/pkg/config"
	"sqlite-p2p/pkg/p2p"
)

// Options configures a replication Service instance.
type Options struct {
	Config        config.ReplicationConfig
	PreSyncBackup bool
	Logger        *slog.Logger
}

// Status describes the live state of the replication Service.
type Status struct {
	Running       bool   `json:"running"`
	NodeID        string `json:"node_id"`
	SwarmTopic    string `json:"swarm_topic"`
	LocalEndpoint string `json:"local_endpoint"`
	PeerCount     int    `json:"peer_count"`
	BackupPath    string `json:"backup_path,omitempty"`
	LastSyncAt    string `json:"last_sync_at,omitempty"`
	LastError     string `json:"last_error,omitempty"`
}

// Service manages sqlite-p2p replication for a database.Manager.
type Service struct {
	mu         sync.RWMutex
	dbManager  *database.Manager
	opts       Options
	engine     *p2p.Engine
	running    bool
	backupPath string
	lastSyncAt string
	lastError  string
}

// NewService creates a new replication Service for the given database manager.
func NewService(dbManager *database.Manager, opts Options) *Service {
	return &Service{
		dbManager: dbManager,
		opts:      opts,
	}
}

// Start initializes the sqlite-p2p engine, optionally creates a pre-sync backup,
// and connects to configured peers.
func (s *Service) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return nil
	}
	if s.dbManager == nil || s.dbManager.GetDB() == nil {
		return fmt.Errorf("database manager is not connected")
	}

	if s.opts.PreSyncBackup {
		backupPath, err := s.dbManager.BackupDatabase("")
		if err != nil {
			return fmt.Errorf("pre-sync backup failed: %w", err)
		}
		s.backupPath = backupPath
	}

	sqlDB, err := s.dbManager.GetDB().DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	topicStr := strings.TrimSpace(s.opts.Config.SwarmTopic)
	if topicStr == "" {
		topicStr = "orez-books-default"
	}
	topic := sha256.Sum256([]byte(topicStr))

	cdcInterval := time.Duration(s.opts.Config.CDCIntervalMs) * time.Millisecond
	if cdcInterval <= 0 {
		cdcInterval = 150 * time.Millisecond
	}

	mode := p2pconfig.CrossLANMode(s.opts.Config.CrossLANMode)
	if mode == "" {
		mode = p2pconfig.CrossLANNone
	}

	engine, err := p2p.OpenEngine(p2p.EngineOptions{
		NodeID:       s.opts.Config.NodeID,
		DBPath:       s.dbManager.GetDBPath(),
		DB:           sqlDB,
		SwarmTopic:   topic,
		CrossLANMode: mode,
		CDCInterval:  cdcInterval,
		Logger:       s.opts.Logger,
	})
	if err != nil {
		return fmt.Errorf("failed to open sqlite-p2p engine: %w", err)
	}

	s.engine = engine
	s.running = true
	s.lastError = ""

	for _, peer := range s.opts.Config.Peers {
		if err := s.connectEndpointLocked(peer.Endpoint); err != nil {
			s.lastError = err.Error()
		}
	}

	return nil
}

// ConnectEndpoint connects directly to a peer at host:port.
func (s *Service) ConnectEndpoint(endpoint string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connectEndpointLocked(endpoint)
}

func (s *Service) connectEndpointLocked(endpoint string) error {
	if !s.running || s.engine == nil || s.engine.Swarm() == nil {
		return fmt.Errorf("replication service is not running")
	}
	host, portStr, err := net.SplitHostPort(strings.TrimSpace(endpoint))
	if err != nil {
		return fmt.Errorf("invalid peer endpoint %q: %w", endpoint, err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		return fmt.Errorf("invalid peer port in %q", endpoint)
	}
	return s.engine.Swarm().ConnectDirect(host, port)
}

// LocalEndpoint returns the local host:port listening address for direct peer connections.
func (s *Service) LocalEndpoint() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.engine == nil || s.engine.Swarm() == nil {
		return ""
	}
	return fmt.Sprintf("127.0.0.1:%d", s.engine.Swarm().Port())
}

// SyncNow flushes pending local CDC changes to the replication feed.
func (s *Service) SyncNow(ctx context.Context) (int, error) {
	s.mu.Lock()
	engine := s.engine
	running := s.running
	s.mu.Unlock()

	if !running || engine == nil {
		return 0, fmt.Errorf("replication service is not running")
	}

	n, err := engine.DrainCDCOutbox(ctx)
	s.mu.Lock()
	if err != nil {
		s.lastError = err.Error()
	} else {
		s.lastSyncAt = time.Now().UTC().Format(time.RFC3339)
		s.lastError = ""
	}
	s.mu.Unlock()
	return n, err
}

// Stop shuts down the sqlite-p2p engine.
func (s *Service) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running || s.engine == nil {
		return nil
	}
	err := s.engine.Close()
	s.engine = nil
	s.running = false
	return err
}

// Status returns a snapshot of the current replication status.
func (s *Service) Status() Status {
	s.mu.RLock()
	defer s.mu.RUnlock()

	peerCount := 0
	localEndpoint := ""
	if s.engine != nil && s.engine.Swarm() != nil {
		peerCount = s.engine.Swarm().PeerCount()
		localEndpoint = fmt.Sprintf("127.0.0.1:%d", s.engine.Swarm().Port())
	}

	return Status{
		Running:       s.running,
		NodeID:        s.opts.Config.NodeID,
		SwarmTopic:    s.opts.Config.SwarmTopic,
		LocalEndpoint: localEndpoint,
		PeerCount:     peerCount,
		BackupPath:    s.backupPath,
		LastSyncAt:    s.lastSyncAt,
		LastError:     s.lastError,
	}
}
