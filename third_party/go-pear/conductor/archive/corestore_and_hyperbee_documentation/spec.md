# Specification: Corestore & Hyperbee Architecture Specifications Documentation

## 1. Overview
This track produces in-depth technical architectural documentation and protocol specifications in [`docs/`](/docs) detailing the implementation of **Corestore** and **Hyperbee** in `go-pear`, including comparisons with Holepunch reference JavaScript libraries, wire formats, key derivation math, and replication protocols.

---

## 2. Documentation Scope

### 2.1 Hyperbee Architecture & Protocol Document (`docs/hyperbee.md`)
1. **B-Tree Data Structure & Flat-Tree Mapping**:
   - Node binary schema with Compact-Encoding serialization.
   - Header Block 0 layout and offset calculation.
   - B-Tree insertion, search, and page split mechanics ($M=16$).
2. **Advanced Semantics**:
   - Compare-and-Swap (CAS) transactional predicates.
   - Batch isolation and atomic multi-key commits.
   - Streaming iterators: Range iterators, Diff streams, and History mutation streams.
3. **Go vs. Node.js Reference Mapping**:
   - Mapping types and functions between `pkg/hyperbee` and `holepunchto/hyperbee`.

### 2.2 Corestore Multi-Core Engine Document (`docs/corestore.md`)
1. **Cryptographic Key Derivation**:
   - Deterministic derivation from 32-byte `primaryKey` using BLAKE2b and Ed25519 seed generation.
   - Namespaces and sub-store isolation.
2. **Session Lifecycle & Deduplication**:
   - Thread-safe in-memory caching and reference counting.
3. **Protomux Replication Subsystem**:
   - Dynamic all-to-all core discovery and channel replication over Protomux.
4. **Go vs. Node.js Reference Mapping**:
   - Mapping types and functions between `pkg/corestore` and `holepunchto/corestore`.

---

## 3. Style & Compliance
- Follow [Go Styleguide](/conductor/code_styleguides/go.md) and [General Styleguide](/conductor/code_styleguides/general.md).
- Strict workspace-relative links in all generated documents.
