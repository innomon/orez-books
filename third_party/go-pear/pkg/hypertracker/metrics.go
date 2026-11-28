package hypertracker

import (
	"encoding/hex"
	"time"
)

// CoreMetrics represents runtime performance metrics for a single Hypercore.
type CoreMetrics struct {
	KeyHex              string  `json:"key"`
	DiscoveryKeyHex     string  `json:"discovery_key"`
	Length              uint64  `json:"length"`
	ContiguousLength    uint64  `json:"contiguous_length"`
	BytesTotal          uint64  `json:"bytes_total"`
	BytesUploaded       uint64  `json:"bytes_uploaded"`
	BytesDownloaded     uint64  `json:"bytes_downloaded"`
	UploadRateBps       float64 `json:"upload_rate_bps"`
	DownloadRateBps     float64 `json:"download_rate_bps"`
	UploadRateFormatted string  `json:"upload_rate"`
	DownloadRateFormat  string  `json:"download_rate"`
	PeersCount          int     `json:"peers_count"`
}

// PeerMetrics represents telemetry for an individual connected swarm peer.
type PeerMetrics struct {
	RemoteKeyHex   string        `json:"remote_key"`
	RemoteAddr     string        `json:"remote_addr"`
	IsInitiator    bool          `json:"is_initiator"`
	ConnectedSince time.Time     `json:"connected_since"`
	Uptime         time.Duration `json:"uptime"`
	BytesSent      uint64        `json:"bytes_sent"`
	BytesReceived  uint64        `json:"bytes_received"`
	BlocksShared   uint64        `json:"blocks_shared"`
	LatencyRTT     time.Duration `json:"latency_rtt"`
}

// SwarmMetrics represents overall telemetry across all swarms and topics.
type SwarmMetrics struct {
	ActivePeersCount    int     `json:"active_peers_count"`
	TotalConnections    uint64  `json:"total_connections"`
	TopicsCount         int     `json:"topics_count"`
	DHTAddr             string  `json:"dht_addr"`
	HolepunchSuccessPct float64 `json:"holepunch_success_pct"`
}

// TelemetrySnapshot represents an atomic point-in-time state of all system metrics.
type TelemetrySnapshot struct {
	Timestamp            time.Time               `json:"timestamp"`
	Cores                map[string]*CoreMetrics `json:"cores"`
	Peers                []*PeerMetrics          `json:"peers"`
	Swarm                *SwarmMetrics           `json:"swarm"`
	TotalBytesUploaded   uint64                  `json:"total_bytes_uploaded"`
	TotalBytesDownloaded uint64                  `json:"total_bytes_downloaded"`
	TotalUploadRate      float64                 `json:"total_upload_rate_bps"`
	TotalDownloadRate    float64                 `json:"total_download_rate_bps"`
	UploadRateFormatted  string                  `json:"total_upload_rate"`
	DownloadRateFormat   string                  `json:"total_download_rate"`
}

func keyToHex(k [32]byte) string {
	return hex.EncodeToString(k[:])
}
