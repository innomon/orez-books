# Specification: GnoVM Hyperbee State Integration & Smart Contract Engine

## 1. Overview
This track integrates the pure Go GnoVM deterministic smart contract execution engine ([`pkg/runtime/gno`](/pkg/runtime/gno)) with **Hyperbee** distributed key-value state feeds ([`pkg/hyperbee`](/pkg/hyperbee)) and **Corestore** ([`pkg/corestore`](/pkg/corestore)). This enables decentralized applications deployed on `go-pear` to run deterministic Gno code that reads and writes contract state stored directly in append-only replicated Merkle trees.

---

## 2. Functional Requirements

### 2.1 Hyperbee State Store for GnoVM (`pkg/runtime/gno/state.go`)
1. **Hyperbee Store Adapter**:
   - Implement GnoVM persistent store interface backed by a dedicated namespaced `Hyperbee` instance.
   - Transactional buffering during contract execution: state writes remain in a `hyperbee.Batch` until transaction success, rolling back on panic or execution error.
2. **Deterministic State Versioning**:
   - Every Gno block / transaction sequence generates a deterministic root hash and mutation index.
   - Support contract state rollbacks and point-in-time state queries via Hyperbee version checkouts.

### 2.2 Autobase Multi-Writer Contract Consensus (`pkg/runtime/gno/consensus.go`)
1. **Multi-Peer Contract Invocation**:
   - Feed contract execution transactions into an `autobase.Autobase` causal linearized log.
   - Replicate transaction streams across peers over Protomux.
   - Deterministically apply transactions in vector-clock order to converge on identical Hyperbee contract state across all swarm participants.

### 2.3 CLI & Contract Tooling
1. **Subcommands**:
   - `pear contract deploy <path/to/gno>`: Package and publish Gno package to Hyperdrive + Hyperbee.
   - `pear contract call <core-key> <func> [args...]`: Execute state-modifying transaction across swarm.
   - `pear contract query <core-key> <func> [args...]`: Read-only local evaluation of contract state.

---

## 3. Architecture & Constraints
- **Zero CGO**: Pure Go runtime compiling with `CGO_ENABLED=0`.
- **Determinism**: Strict deterministic execution across diverse CPU architectures.
- **Path Policy**: Workspace-relative paths in code and markdown files.
