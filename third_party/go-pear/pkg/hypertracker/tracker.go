package hypertracker

import (
	"context"
	"encoding/hex"
	"sync"
	"sync/atomic"
	"time"

	"go-pear/pkg/hypercore"
	"go-pear/pkg/hyperswarm"
)

// DefaultTracker is a globally shared tracker instance.
var DefaultTracker = New()

// CoreTracker maintains state counters and rolling throughput for a specific Hypercore.
type CoreTracker struct {
	mu           sync.RWMutex
	core         *hypercore.Hypercore
	uploaded     atomic.Uint64
	downloaded   atomic.Uint64
	upRate       *RollingRate
	downRate     *RollingRate
	peersTracker map[[32]byte]bool
}

// SwarmTracker monitors a Hyperswarm instance.
type SwarmTracker struct {
	swarm *hyperswarm.Swarm
}

// PeerTracker tracks statistics for a connected peer.
type PeerTracker struct {
	remoteKey      [32]byte
	remoteAddr     string
	isInitiator    bool
	connectedSince time.Time
	bytesSent      atomic.Uint64
	bytesReceived  atomic.Uint64
	blocksShared   atomic.Uint64
	latencyRTT     time.Duration
}

// Tracker coordinates real-time telemetry across all Hypercores, swarms, and peers.
type Tracker struct {
	mu                sync.RWMutex
	cores             map[[32]byte]*CoreTracker
	swarms            []*SwarmTracker
	peers             map[string]*PeerTracker
	totalUpRate       *RollingRate
	totalDownRate     *RollingRate
	holepunchAttempts atomic.Uint64
	holepunchSuccess  atomic.Uint64
}

// New creates an initialized Tracker.
func New() *Tracker {
	return &Tracker{
		cores:         make(map[[32]byte]*CoreTracker),
		swarms:        make([]*SwarmTracker, 0),
		peers:         make(map[string]*PeerTracker),
		totalUpRate:   NewRollingRate(5 * time.Second),
		totalDownRate: NewRollingRate(5 * time.Second),
	}
}

// TrackCore registers a Hypercore instance for telemetry monitoring.
func (t *Tracker) TrackCore(core *hypercore.Hypercore) *CoreTracker {
	if core == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	if existing, ok := t.cores[core.Key]; ok {
		return existing
	}

	ct := &CoreTracker{
		core:         core,
		upRate:       NewRollingRate(5 * time.Second),
		downRate:     NewRollingRate(5 * time.Second),
		peersTracker: make(map[[32]byte]bool),
	}
	t.cores[core.Key] = ct
	return ct
}

// TrackSwarm registers a Hyperswarm instance for network metrics.
func (t *Tracker) TrackSwarm(swarm *hyperswarm.Swarm) *SwarmTracker {
	if swarm == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	st := &SwarmTracker{swarm: swarm}
	t.swarms = append(t.swarms, st)
	return st
}

// RecordUpload logs uploaded bytes for a Hypercore and peer.
func (t *Tracker) RecordUpload(key [32]byte, bytes uint64) {
	t.mu.RLock()
	ct, ok := t.cores[key]
	t.mu.RUnlock()

	if ok && ct != nil {
		ct.uploaded.Add(bytes)
		ct.upRate.Add(bytes)
	}
	t.totalUpRate.Add(bytes)
}

// RecordDownload logs downloaded bytes for a Hypercore and peer.
func (t *Tracker) RecordDownload(key [32]byte, bytes uint64) {
	t.mu.RLock()
	ct, ok := t.cores[key]
	t.mu.RUnlock()

	if ok && ct != nil {
		ct.downloaded.Add(bytes)
		ct.downRate.Add(bytes)
	}
	t.totalDownRate.Add(bytes)
}

// RecordPeerActivity logs peer transmission bytes.
func (t *Tracker) RecordPeerActivity(remoteAddr string, sent, recv uint64) {
	t.mu.Lock()
	defer t.mu.Unlock()

	pt, ok := t.peers[remoteAddr]
	if !ok {
		pt = &PeerTracker{
			remoteAddr:     remoteAddr,
			connectedSince: time.Now(),
		}
		t.peers[remoteAddr] = pt
	}

	if sent > 0 {
		pt.bytesSent.Add(sent)
	}
	if recv > 0 {
		pt.bytesReceived.Add(recv)
	}
}

// RecordPeerConnection logs a newly connected peer with its remote public key and role.
func (t *Tracker) RecordPeerConnection(remoteAddr string, remoteKey [32]byte, isInitiator bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	pt, ok := t.peers[remoteAddr]
	if !ok {
		pt = &PeerTracker{
			remoteKey:      remoteKey,
			remoteAddr:     remoteAddr,
			isInitiator:    isInitiator,
			connectedSince: time.Now(),
		}
		t.peers[remoteAddr] = pt
	} else {
		pt.remoteKey = remoteKey
		pt.isInitiator = isInitiator
	}
}

// RecordPeerDisconnect removes a disconnected peer to prevent unbounded memory growth.
func (t *Tracker) RecordPeerDisconnect(remoteAddr string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.peers, remoteAddr)
}

// RecordHolepunch tracks an attempted UDP holepunch outcome.
func (t *Tracker) RecordHolepunch(success bool) {
	t.holepunchAttempts.Add(1)
	if success {
		t.holepunchSuccess.Add(1)
	}
}

// Snapshot produces an atomic point-in-time state of all system metrics.
func (t *Tracker) Snapshot() *TelemetrySnapshot {
	t.mu.RLock()
	defer t.mu.RUnlock()

	coresMap := make(map[string]*CoreMetrics)
	var totalUploaded, totalDownloaded uint64

	for key, ct := range t.cores {
		keyHex := hex.EncodeToString(key[:])
		discKey := hex.EncodeToString(ct.core.DiscoveryKey[:])

		upBytes := ct.uploaded.Load()
		downBytes := ct.downloaded.Load()
		totalUploaded += upBytes
		totalDownloaded += downBytes

		upRate := ct.upRate.Rate()
		downRate := ct.downRate.Rate()

		var contiguousLen uint64
		if ct.core.Bitfield != nil {
			contiguousLen = ct.core.Bitfield.ContiguousLength()
		}

		coresMap[keyHex] = &CoreMetrics{
			KeyHex:              keyHex,
			DiscoveryKeyHex:     discKey,
			Length:              ct.core.Length(),
			ContiguousLength:    contiguousLen,
			BytesTotal:          ct.core.ByteLength(),
			BytesUploaded:       upBytes,
			BytesDownloaded:     downBytes,
			UploadRateBps:       upRate,
			DownloadRateBps:     downRate,
			UploadRateFormatted: FormatRate(upRate),
			DownloadRateFormat:  FormatRate(downRate),
			PeersCount:          len(ct.peersTracker),
		}
	}

	peersList := make([]*PeerMetrics, 0, len(t.peers))
	for _, pt := range t.peers {
		peersList = append(peersList, &PeerMetrics{
			RemoteKeyHex:   hex.EncodeToString(pt.remoteKey[:]),
			RemoteAddr:     pt.remoteAddr,
			IsInitiator:    pt.isInitiator,
			ConnectedSince: pt.connectedSince,
			Uptime:         time.Since(pt.connectedSince),
			BytesSent:      pt.bytesSent.Load(),
			BytesReceived:  pt.bytesReceived.Load(),
			BlocksShared:   pt.blocksShared.Load(),
			LatencyRTT:     pt.latencyRTT,
		})
	}

	attempts := t.holepunchAttempts.Load()
	success := t.holepunchSuccess.Load()
	var holepunchPct float64
	if attempts > 0 {
		holepunchPct = (float64(success) / float64(attempts)) * 100.0
	}

	swarmMet := &SwarmMetrics{
		ActivePeersCount:    len(t.peers),
		TotalConnections:    uint64(len(t.peers)),
		HolepunchSuccessPct: holepunchPct,
	}
	if len(t.swarms) > 0 && t.swarms[0].swarm != nil {
		if dht := t.swarms[0].swarm.DHT(); dht != nil {
			swarmMet.DHTAddr = dht.Addr().String()
		}
	}

	totUpRate := t.totalUpRate.Rate()
	totDownRate := t.totalDownRate.Rate()

	return &TelemetrySnapshot{
		Timestamp:            time.Now(),
		Cores:                coresMap,
		Peers:                peersList,
		Swarm:                swarmMet,
		TotalBytesUploaded:   totalUploaded,
		TotalBytesDownloaded: totalDownloaded,
		TotalUploadRate:      totUpRate,
		TotalDownloadRate:    totDownRate,
		UploadRateFormatted:  FormatRate(totUpRate),
		DownloadRateFormat:   FormatRate(totDownRate),
	}
}

// Subscribe returns a channel emitting periodic TelemetrySnapshots until ctx is done.
func (t *Tracker) Subscribe(ctx context.Context, interval time.Duration) <-chan *TelemetrySnapshot {
	if interval <= 0 {
		interval = 1 * time.Second
	}

	ch := make(chan *TelemetrySnapshot, 8)
	go func() {
		defer close(ch)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				snap := t.Snapshot()
				select {
				case ch <- snap:
				default:
				}
			}
		}
	}()

	return ch
}
