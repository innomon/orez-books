package config

import (
	"encoding/json"
	"fmt"
	"strings"
)

const replicationConfigKey = "replication"

// PeerConfig describes a configured P2P replication peer.
type PeerConfig struct {
	ID       string `json:"id"`
	Endpoint string `json:"endpoint"`
	Label    string `json:"label,omitempty"`
}

// ReplicationConfig holds P2P replication settings persisted in Config.
type ReplicationConfig struct {
	Enabled       bool         `json:"enabled"`
	NodeID        string       `json:"node_id"`
	SwarmTopic    string       `json:"swarm_topic"`
	CrossLANMode  string       `json:"cross_lan_mode,omitempty"`
	CDCIntervalMs int          `json:"cdc_interval_ms,omitempty"`
	NostrRelays   []string     `json:"nostr_relays,omitempty"`
	Peers         []PeerConfig `json:"peers,omitempty"`
}

// GetReplicationConfig returns the current replication configuration.
func (c *Config) GetReplicationConfig() ReplicationConfig {
	raw := c.Get(replicationConfigKey)
	if raw == nil {
		return ReplicationConfig{
			CrossLANMode:  "none",
			CDCIntervalMs: 150,
		}
	}

	b, err := json.Marshal(raw)
	if err != nil {
		return ReplicationConfig{CrossLANMode: "none", CDCIntervalMs: 150}
	}

	var rc ReplicationConfig
	if err := json.Unmarshal(b, &rc); err != nil {
		return ReplicationConfig{CrossLANMode: "none", CDCIntervalMs: 150}
	}
	if rc.CrossLANMode == "" {
		rc.CrossLANMode = "none"
	}
	if rc.CDCIntervalMs <= 0 {
		rc.CDCIntervalMs = 150
	}
	return rc
}

// SaveReplicationConfig persists the replication configuration to disk.
func (c *Config) SaveReplicationConfig(rc ReplicationConfig) error {
	return c.Set(replicationConfigKey, rc)
}

// AddPeer adds or updates a peer by ID in the replication configuration.
func (c *Config) AddPeer(peer PeerConfig) error {
	if strings.TrimSpace(peer.ID) == "" {
		return fmt.Errorf("peer id is required")
	}
	if strings.TrimSpace(peer.Endpoint) == "" {
		return fmt.Errorf("peer endpoint is required")
	}

	rc := c.GetReplicationConfig()
	updated := false
	for i, existing := range rc.Peers {
		if existing.ID == peer.ID {
			rc.Peers[i] = peer
			updated = true
			break
		}
	}
	if !updated {
		rc.Peers = append(rc.Peers, peer)
	}
	return c.SaveReplicationConfig(rc)
}

// RemovePeer removes a peer by ID from the replication configuration.
func (c *Config) RemovePeer(id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("peer id is required")
	}
	rc := c.GetReplicationConfig()
	filtered := make([]PeerConfig, 0, len(rc.Peers))
	for _, p := range rc.Peers {
		if p.ID != id {
			filtered = append(filtered, p)
		}
	}
	rc.Peers = filtered
	return c.SaveReplicationConfig(rc)
}

// CommandHandler handles a handcrafted CLI subcommand.
type CommandHandler func(args []string) (string, error)

// CommandRegistry is a handcrafted registry for replication CLI commands.
type CommandRegistry struct {
	handlers map[string]CommandHandler
}

// NewReplicationCommandRegistry creates a handcrafted CLI command registry bound to cfg.
func NewReplicationCommandRegistry(cfg *Config) *CommandRegistry {
	reg := &CommandRegistry{handlers: make(map[string]CommandHandler)}

	reg.Register("status", func(_ []string) (string, error) {
		rc := cfg.GetReplicationConfig()
		return fmt.Sprintf("enabled=%v node_id=%s topic=%s mode=%s peers=%d",
			rc.Enabled, rc.NodeID, rc.SwarmTopic, rc.CrossLANMode, len(rc.Peers)), nil
	})
	reg.Register("enable", func(_ []string) (string, error) {
		rc := cfg.GetReplicationConfig()
		rc.Enabled = true
		if err := cfg.SaveReplicationConfig(rc); err != nil {
			return "", err
		}
		return "replication enabled", nil
	})
	reg.Register("disable", func(_ []string) (string, error) {
		rc := cfg.GetReplicationConfig()
		rc.Enabled = false
		if err := cfg.SaveReplicationConfig(rc); err != nil {
			return "", err
		}
		return "replication disabled", nil
	})
	reg.Register("node-id", func(args []string) (string, error) {
		if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
			return "", fmt.Errorf("usage: node-id <id>")
		}
		rc := cfg.GetReplicationConfig()
		rc.NodeID = args[0]
		if err := cfg.SaveReplicationConfig(rc); err != nil {
			return "", err
		}
		return fmt.Sprintf("node_id=%s", rc.NodeID), nil
	})
	reg.Register("topic", func(args []string) (string, error) {
		if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
			return "", fmt.Errorf("usage: topic <swarm_topic>")
		}
		rc := cfg.GetReplicationConfig()
		rc.SwarmTopic = args[0]
		if err := cfg.SaveReplicationConfig(rc); err != nil {
			return "", err
		}
		return fmt.Sprintf("swarm_topic=%s", rc.SwarmTopic), nil
	})
	reg.Register("peer-add", func(args []string) (string, error) {
		if len(args) < 2 {
			return "", fmt.Errorf("usage: peer-add <id> <endpoint> [label]")
		}
		label := ""
		if len(args) >= 3 {
			label = args[2]
		}
		if err := cfg.AddPeer(PeerConfig{ID: args[0], Endpoint: args[1], Label: label}); err != nil {
			return "", err
		}
		return fmt.Sprintf("peer %s added", args[0]), nil
	})
	reg.Register("peer-remove", func(args []string) (string, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("usage: peer-remove <id>")
		}
		if err := cfg.RemovePeer(args[0]); err != nil {
			return "", err
		}
		return fmt.Sprintf("peer %s removed", args[0]), nil
	})
	reg.Register("peer-list", func(_ []string) (string, error) {
		rc := cfg.GetReplicationConfig()
		b, err := json.Marshal(rc.Peers)
		if err != nil {
			return "", err
		}
		return string(b), nil
	})

	return reg
}

// Register adds a command handler to the registry.
func (r *CommandRegistry) Register(name string, handler CommandHandler) {
	r.handlers[name] = handler
}

// Dispatch executes a command by name with the provided arguments.
func (r *CommandRegistry) Dispatch(args []string) (string, error) {
	if len(args) == 0 {
		return "", fmt.Errorf("no command provided; available: status, enable, disable, node-id, topic, peer-add, peer-remove, peer-list")
	}
	handler, ok := r.handlers[args[0]]
	if !ok {
		return "", fmt.Errorf("unknown command %q", args[0])
	}
	return handler(args[1:])
}
