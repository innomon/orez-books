package corestore

import (
	"errors"
	"net"

	"go-pear/pkg/hypercore"
	"go-pear/pkg/policy"
	"go-pear/pkg/protomux"
)

var (
	// ErrPeerBlockedByPolicy is returned when replication with a peer is disallowed by policy.
	ErrPeerBlockedByPolicy = errors.New("corestore: peer blocked by replication policy")
)

// ReplicationSession manages all-to-all Protomux replication for a Corestore over a multiplexed connection.
type ReplicationSession struct {
	store         *Corestore
	mux           *protomux.Multiplexer
	isInitiator   bool
	handshakeHash [32]byte
	remotePK      [32]byte
	peers         map[[32]byte]*hypercore.ReplicatorPeer
}

// Replicate creates a Protomux multiplexer on the connection and replicates all current and future Hypercores.
func (cs *Corestore) Replicate(conn net.Conn, isInitiator bool, handshakeHash [32]byte) (*ReplicationSession, error) {
	mux := protomux.NewMultiplexer(conn)
	return cs.Attach(mux, isInitiator, handshakeHash)
}

// ReplicateWithPolicy replicates over a connection while enforcing an explicit or Corestore policy.
func (cs *Corestore) ReplicateWithPolicy(conn net.Conn, isInitiator bool, handshakeHash [32]byte, remotePK [32]byte, pol *policy.ReplicationPolicy) (*ReplicationSession, error) {
	mux := protomux.NewMultiplexer(conn)
	return cs.AttachWithPolicy(mux, isInitiator, handshakeHash, remotePK, pol)
}

// Attach binds the Corestore's cores to an existing Protomux multiplexer.
func (cs *Corestore) Attach(mux *protomux.Multiplexer, isInitiator bool, handshakeHash [32]byte) (*ReplicationSession, error) {
	var remotePK [32]byte
	if kp, ok := mux.Conn().(interface{ RemotePublicKey() [32]byte }); ok {
		remotePK = kp.RemotePublicKey()
	}
	return cs.AttachWithPolicy(mux, isInitiator, handshakeHash, remotePK, cs.Policy())
}

// AttachWithPolicy binds the Corestore's cores to an existing Protomux multiplexer while evaluating the given policy.
func (cs *Corestore) AttachWithPolicy(mux *protomux.Multiplexer, isInitiator bool, handshakeHash [32]byte, remotePK [32]byte, pol *policy.ReplicationPolicy) (*ReplicationSession, error) {
	if pol == nil {
		pol = cs.Policy()
	}
	if pol != nil && remotePK != [32]byte{} && !pol.IsAllowed(remotePK) {
		return nil, ErrPeerBlockedByPolicy
	}

	cs.mu.Lock()
	defer cs.mu.Unlock()

	session := &ReplicationSession{
		store:         cs,
		mux:           mux,
		isInitiator:   isInitiator,
		handshakeHash: handshakeHash,
		remotePK:      remotePK,
		peers:         make(map[[32]byte]*hypercore.ReplicatorPeer),
	}

	// Attach all existing cores
	for _, core := range cs.cores {
		session.attachCore(core)
	}

	// Dynamically attach future cores
	cs.onCoreCreated = append(cs.onCoreCreated, func(core *hypercore.Hypercore) {
		session.attachCore(core)
	})

	return session, nil
}

func (rs *ReplicationSession) attachCore(core *hypercore.Hypercore) {
	if _, ok := rs.peers[core.Key]; ok {
		return
	}
	peer, err := core.AttachReplicator(rs.mux, rs.isInitiator, rs.handshakeHash)
	if err == nil && peer != nil {
		rs.peers[core.Key] = peer
	}
}

// Multiplexer returns the underlying Protomux multiplexer.
func (rs *ReplicationSession) Multiplexer() *protomux.Multiplexer {
	return rs.mux
}

// RemotePublicKey returns the authenticated remote peer public key, if known.
func (rs *ReplicationSession) RemotePublicKey() [32]byte {
	return rs.remotePK
}
