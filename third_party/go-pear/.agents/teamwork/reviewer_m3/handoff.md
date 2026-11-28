# Milestone 3 Code Review Report: Virtual Drives, Telemetry & Policy

## Review Summary

**Verdict**: REQUEST_CHANGES
**Overall Risk Assessment**: CRITICAL
**Integrity Status**: FAILED — Multiple facade implementations and hardcoded telemetry metrics identified (Tagged as INTEGRITY VIOLATION).

This report delivers a comprehensive static, semantic, protocol, and adversarial security review of the 6 Milestone 3 packages in `go-pear`:
1. `pkg/hyperdrive`
2. `pkg/localdrive`
3. `pkg/mirrordrive`
4. `pkg/hypertracker`
5. `pkg/policy`
6. `pkg/logger`

All 21 Go source files and relevant integration suites (`/tests/interop/hyperdrive_interop_test.go`, `/tests/replication_gating_test.go`) were analyzed against Go language idioms (`/conductor/code_styleguides/go.md`), Holepunch hyperdrive v11 specifications, zero-dependency requirements (`CGO_ENABLED=0`), and adversarial attack vectors.

### Finding Count by Severity
| Severity | Count | Notes |
|:---|:---:|:---|
| **CRITICAL** | 5 | 1 Integrity Violation, 2 Infinite Recursion Panics, 2 Path Traversal/Symlink Security Flaws |
| **HIGH** | 9 | 1 Integrity Violation, 2 Host Security Escapes, 1 Fail-Open Gating, 1 OOM Risk, 4 Protocol/Arch Flaws |
| **MEDIUM** | 6 | Memory Churn, Rate Clamping, Hash Verification Omission, Symlink Packing Gaps |
| **LOW / INFO** | 5 | Naming Inconsistencies, Global State Side-Effects, Dead Struct Fields |
| **TOTAL** | **25** | |

### Top 5 Most Impactful Issues
1. **Critical Integrity Violation in Telemetry (`pkg/hypertracker/tracker.go:208, 186`)**: `HolepunchSuccessPct: 100.0` is hardcoded; `peersTracker` is never updated (always returning 0); and peer telemetry (`RemoteKeyHex`, `blocksShared`, `latencyRTT`) is emitted as dummy zero-values.
2. **Path Traversal / Zip Slip Arbitrary File Overwrite (`pkg/hyperdrive/stage.go:126-157`)**: `ExtractDrive` fails to validate path boundaries when extracting files or symlinks, enabling arbitrary file overwrite and host filesystem escape.
3. **Infinite Recursion / Stack Overflow Panics on Cyclic Symlinks (`pkg/hyperdrive/drive.go:260`, `pkg/localdrive/localdrive.go:147`, `pkg/mirrordrive/mirror.go:94`)**: Unconditional recursion when dereferencing symlinks triggers fatal runtime stack overflows without recovery.
4. **Sibling Directory Traversal Prefix Bypass (`pkg/localdrive/localdrive.go:80-82`)**: Using `strings.HasPrefix(cleanFull, d.root)` without a trailing path separator allows escaping the root directory into sibling directories (e.g. `/app/data_private`).
5. **Memory Exhaustion via Whole-File Buffering in Mirroring (`pkg/mirrordrive/mirror.go:94-109`)**: `Mirror` buffers entire files into RAM via `src.Get`, creating denial of service via Out-Of-Memory crashes on multi-gigabyte transfers.

---

## 1. Observation

Direct code observations from the reviewed packages:

1. **`pkg/hyperdrive/drive.go:260-263` & `drive.go:413-415`**:
   ```go
   if entry.LinkName != "" {
       // Follow symlink
       return d.Get(entry.LinkName)
   }
   ```
   No depth counter or cycle detection set exists. Calling `Get` or `CreateReadStream` on a self-referential symlink (e.g. `Symlink("/a", "/a")`) recurses infinitely until stack exhaustion.

2. **`pkg/hyperdrive/stage.go:126-128, 154`**:
   ```go
   relPath := strings.TrimPrefix(entry.Path, "/")
   targetPath := filepath.Join(cleanDest, filepath.FromSlash(relPath))
   ...
   if err := os.WriteFile(targetPath, data, perm); err != nil {
   ```
   If `entry.Path` contains `../../`, `filepath.Join(cleanDest, ...)` resolves outside `cleanDest` directly into parent directories.

3. **`pkg/localdrive/localdrive.go:80-82`**:
   ```go
   if !strings.HasPrefix(cleanFull, d.root) {
       return "", ErrPathEscapesRoot
   }
   ```
   If `d.root` is `/var/app/data`, a `cleanFull` path of `/var/app/data_private/keys.pem` passes the check because `/var/app/data_private` begins with `/var/app/data`.

4. **`pkg/hypertracker/tracker.go:208-210`**:
   ```go
   swarmMet := &SwarmMetrics{
       ActivePeersCount:    len(t.peers),
       TotalConnections:    uint64(len(t.peers)),
       HolepunchSuccessPct: 100.0,
   }
   ```
   `HolepunchSuccessPct` is hardcoded to 100.0 without querying the DHT or connection stats.

5. **`pkg/hypertracker/tracker.go:25, 82, 186`**:
   `peersTracker map[[32]byte]bool` is initialized on `CoreTracker`, but no code in the entire repository ever mutates or populates it. `PeersCount: len(ct.peersTracker)` always produces 0.

6. **`pkg/mirrordrive/mirror.go:290-326`**:
   `ConcurrentPool` is declared and tested in `mirror_test.go`, but is never invoked anywhere in `Mirror`, `Diff`, or `Live`.

---

## 2. Logic Chain

1. In `pkg/hyperdrive`, symlink dereferencing assumes acyclic DAG structures without enforcing this precondition in code. Because symlinks can be created arbitrarily, an attacker or corrupted archive can introduce cyclic references, immediately causing an unrecoverable runtime crash.
2. In `stage.go` and `localdrive.go`, filesystem operations accept user-controlled path strings. Standard Go path handling (`filepath.Join`, `strings.HasPrefix`) requires explicit directory separator checks (`cleanFull == root || strings.HasPrefix(cleanFull, root + string(filepath.Separator))`) to prevent boundary escapes. Missing these checks results in arbitrary file write and sibling directory traversal.
3. In `pkg/hypertracker`, metrics exposed to consumers in `TelemetrySnapshot` contain values that do not correspond to underlying state (`HolepunchSuccessPct: 100.0`, `len(peersTracker) == 0`, and `remoteKey == [32]byte{}`). This constitutes a facade implementation where the API contract promises live telemetry but delivers fabricated or unpopulated values.
4. In `pkg/mirrordrive`, `ConcurrentPool` is an isolated construct tested with a standalone dummy math loop while `Mirror` remains single-threaded. This creates the illusion of concurrent transfer capabilities without actual integration.
5. In accordance with system instructions, the presence of dummy/facade implementations and hardcoded metric outputs mandates a verdict of `REQUEST_CHANGES` with `INTEGRITY VIOLATION` tags.

---

## 3. Caveats

- Unit test suites in all 6 packages pass under `go test ./...` with `CGO_ENABLED=0` because the existing tests do not exercise cyclic symlinks, path traversal vectors, sibling prefix collisions, or high-volume rolling rate throughput.
- Concurrency race testing (`-race`) requires `CGO_ENABLED=1`, which is not supported by the zero-dependency pure Go constraint on this architecture. Thread safety was evaluated via static semantic analysis of lock acquisitions across struct members.

---

## 4. Conclusion

The Milestone 3 packages implement functional baseline primitives for in-memory virtual drives, local filesystem access, differential mirroring, and JSON logging. However, the codebase contains critical security vulnerabilities (Zip Slip, prefix traversal bypass, unvalidated host symlink creation), denial-of-service failure modes (cyclic symlink infinite recursion, whole-file RAM buffering), and integrity violations (hardcoded telemetry metrics, unused facade concurrency pools).

**Final Assessment**: **REQUEST_CHANGES**. The implementation cannot be approved for integration until the integrity violations and critical security flaws are addressed.

---

## 5. Verification Method

To independently verify the observations:
1. **Baseline Test Execution**:
   ```bash
   go test -v -count=1 ./pkg/hyperdrive/... ./pkg/localdrive/... ./pkg/mirrordrive/... ./pkg/hypertracker/... ./pkg/policy/... ./pkg/logger/...
   ```
2. **Inspect Sibling Prefix Traversal in `pkg/localdrive/localdrive.go:80`**:
   Observe `strings.HasPrefix(cleanFull, d.root)` without separator check.
3. **Inspect Zip Slip in `pkg/hyperdrive/stage.go:126-157`**:
   Observe `filepath.Join(cleanDest, filepath.FromSlash(relPath))` where `relPath` can contain `../`.
4. **Inspect Facade Telemetry in `pkg/hypertracker/tracker.go`**:
   Verify line 208 (`HolepunchSuccessPct: 100.0`) and search for references to `peersTracker` (only lines 25, 82, and 186 exist).
5. **Inspect Unused `ConcurrentPool` in `pkg/mirrordrive/mirror.go`**:
   Search for calls to `NewConcurrentPool` across `pkg/mirrordrive/mirror.go`. It is never called outside `mirror_test.go`.

---

## Detailed Per-Package Findings

---

## pkg/hyperdrive

### [CRITICAL] Infinite recursion and stack overflow crash on cyclic symlinks
**File:** `pkg/hyperdrive/drive.go` (line 260)
**Dimension:** Correctness
**Finding:** In `Drive.Get(filePath)` (lines 260-263) and `Drive.CreateReadStream(filePath)` (lines 413-415), if `entry.LinkName != ""`, the method unconditionally calls itself recursively: `return d.Get(entry.LinkName)`. If a symlink points to itself (`/loop -> /loop`) or two symlinks form a cycle (`/a -> /b` and `/b -> /a`), calling `Get` or `CreateReadStream` results in unbounded recursion with no cycle detection and no hop limit. The Go runtime crashes with `fatal error: stack overflow` (killing the entire process).
**Suggestion:** Implement cycle detection and a maximum recursion depth (e.g. `maxSymlinkHops = 32`). Track visited paths in a `map[string]bool` passed through an unexported helper `getWithDepth`, and return `ErrSymlinkLoop = errors.New("hyperdrive: symlink loop detected")` when a cycle or hop limit is exceeded.

### [CRITICAL] Path traversal (Zip Slip) arbitrary file overwrite in ExtractDrive
**File:** `pkg/hyperdrive/stage.go` (lines 126-128, 154)
**Dimension:** Security
**Finding:** In `ExtractDrive`, the extraction loop derives target paths using:
`relPath := strings.TrimPrefix(entry.Path, "/")`
`targetPath := filepath.Join(cleanDest, filepath.FromSlash(relPath))`
If an entry path in the Hyperdrive metadata contains `../../etc/cron.d/malicious`, `strings.TrimPrefix` strips the leading slash, leaving `../../etc/cron.d/malicious`. `filepath.Join(cleanDest, ...)` cleans and resolves the path outside `cleanDest`. `os.WriteFile(targetPath, data, perm)` will then write files to arbitrary locations on the host filesystem with arbitrary permissions.
**Suggestion:** Enforce strict containment validation:
```go
cleanDest, err := filepath.Abs(destDir)
if err != nil { return err }
...
targetPath := filepath.Clean(filepath.Join(cleanDest, filepath.FromSlash(relPath)))
if targetPath != cleanDest && !strings.HasPrefix(targetPath, cleanDest+string(filepath.Separator)) {
    return fmt.Errorf("security error: path %q escapes destination directory", entry.Path)
}
```

### [CRITICAL] Arbitrary host symlink creation during extraction
**File:** `pkg/hyperdrive/stage.go` (lines 129-137)
**Dimension:** Security
**Finding:** In `ExtractDrive`, if `entry.LinkName != ""`, the function executes:
`os.Symlink(entry.LinkName, targetPath)`
The symlink target is not validated. If `entry.LinkName` points to `/etc/shadow` or `../../../../root/.ssh/id_rsa`, an arbitrary symlink is created on the host filesystem pointing outside `destDir`. If subsequent entries write into files inside that directory path, they will write through the symlink to overwrite sensitive host files.
**Suggestion:** Validate that `entry.LinkName` resolves within `cleanDest`. For relative targets, evaluate `filepath.Join(filepath.Dir(targetPath), entry.LinkName)` and ensure it remains strictly inside `cleanDest`. If the target is absolute or escapes `cleanDest`, reject the extraction or return an error.

### [HIGH] Silent error swallowing during Entry metadata decoding
**File:** `pkg/hyperdrive/entry.go` (lines 160-170)
**Dimension:** Correctness
**Finding:** In `DecodeEntry`, when decoding `mtime` and `ctime`:
```go
mtime, err := compactenc.DecodeInt(state)
if err != nil {
    mtime = time.Now().Unix()
}
entry.Mtime = mtime

ctime, err := compactenc.DecodeInt(state)
if err != nil {
    ctime = mtime
}
entry.Ctime = ctime
```
If `DecodeInt` encounters a truncated buffer or malformed varint, the error is discarded and replaced with `time.Now().Unix()`. Decoding then proceeds to attempt reading `Metadata` from an exhausted buffer, either causing misleading downstream errors or masking corrupted entry records.
**Suggestion:** Propagate decoding errors explicitly:
```go
mtime, err := compactenc.DecodeInt(state)
if err != nil {
    return nil, fmt.Errorf("failed to decode entry mtime: %w", err)
}
entry.Mtime = mtime
```

### [MEDIUM] Blob packing (ByteOffset > 0) never generated on write operations
**File:** `pkg/hyperdrive/blobs.go` (lines 128-133, 149-155)
**Dimension:** Protocol
**Finding:** In Holepunch Hyperdrive v11, `Hyperblobs` supports packing small files into shared Hypercore blocks using non-zero `ByteOffset` and `ByteLength` to prevent bloating the content Hypercore with many tiny blocks. In `Hyperblobs.Put` and `BlobWriteStream`, `ByteOffset` is always hardcoded to `0`. Every file (even 1 byte) consumes an entire standalone block. While `Get` and `CreateReadStream` support reading byte offsets, the drive cannot generate packed blocks.
**Suggestion:** Implement small-file block packing in `Hyperblobs.Put` for payloads below a configured threshold (e.g. < 16KB), appending small payloads into a shared block and setting `ByteOffset` accordingly.

### [MEDIUM] Inconsistent method signature for CreateWriteStream breaks interface polymorphism
**File:** `pkg/hyperdrive/drive.go` (line 434)
**Dimension:** Architecture
**Finding:** `hyperdrive.Drive.CreateWriteStream` returns concrete `(*DriveWriteStream, error)`, whereas `localdrive.LocalDrive.CreateWriteStream` returns `(io.WriteCloser, error)`. Because Go interfaces require exact matching return types, no common virtual drive interface can abstract streaming writes across both drive implementations.
**Suggestion:** Change `Drive.CreateWriteStream` signature to return `(io.WriteCloser, error)` or define an interface `WriteStream` implemented by both.

### [LOW] Dead / Facade field Hash [32]byte on Entry struct
**File:** `pkg/hyperdrive/entry.go` (line 33)
**Dimension:** Architecture
**Finding:** `Entry` defines a compatibility field `Hash [32]byte`. However, it is never populated in `PutWithOpts`, never serialized in `EncodeEntry`, and never decoded in `DecodeEntry`. It is dead facade code.
**Suggestion:** Either implement BLAKE2b content hashing in `PutWithOpts` and encode it under an Entry flag bit, or delete the field to avoid misleading consumers.

---

## pkg/localdrive

### [CRITICAL] Infinite recursion and stack overflow crash on cyclic symlinks
**File:** `pkg/localdrive/localdrive.go` (lines 147-150, 399-402)
**Dimension:** Correctness
**Finding:** In `LocalDrive.Get(filePath)` and `LocalDrive.CreateReadStream(filePath)`:
```go
if entry.LinkName != "" {
    // Follow symlink
    return d.Get(entry.LinkName)
}
```
If a local symlink points to itself or participates in a symlink cycle, `Get` and `CreateReadStream` recurse infinitely until the Go runtime runs out of stack space and terminates with a fatal stack overflow crash.
**Suggestion:** Add a recursion depth limiter (e.g. max 32 hops) and visited path tracking set to terminate cycles with `ErrTooManySymlinks`.

### [HIGH] Directory traversal and sibling prefix bypass in resolveDiskPath
**File:** `pkg/localdrive/localdrive.go` (lines 80-82)
**Dimension:** Security
**Finding:** `resolveDiskPath` verifies that a path stays inside the drive root using:
`if !strings.HasPrefix(cleanFull, d.root)`
If `d.root` is `/var/app/data`, any path resolving to `/var/app/data_private/keys.pem` passes this check because the string `/var/app/data_private` starts with `/var/app/data`. An attacker can escape the designated root and access sibling directories with shared prefix names.
**Suggestion:** Enforce boundary checks using the path separator:
```go
if cleanFull != d.root && !strings.HasPrefix(cleanFull, d.root+string(filepath.Separator)) {
    return "", ErrPathEscapesRoot
}
```
Alternatively, use `rel, err := filepath.Rel(d.root, cleanFull)` and check that `err == nil && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)`.

### [HIGH] Arbitrary host symlink creation allowing filesystem escape
**File:** `pkg/localdrive/localdrive.go` (lines 234-237)
**Dimension:** Security
**Finding:** In `LocalDrive.Symlink(linkPath string, targetPath string)`:
`if err := os.Symlink(filepath.FromSlash(targetPath), diskLink); err != nil`
`targetPath` is passed directly to `os.Symlink` without verifying that it resides within `d.root`. A caller can create symlinks pointing to `/etc/shadow` or sensitive user directories. Subsequent calls to `drive.Get(linkPath)` or `CreateReadStream(linkPath)` will read arbitrary host files outside the drive root.
**Suggestion:** Validate `targetPath` against `d.root`. If relative, verify that `filepath.Join(filepath.Dir(diskLink), targetPath)` does not escape `d.root`. If absolute, verify that it resides within `d.root`.

### [MEDIUM] Unbounded watcher channel registration and memory leak in Watch()
**File:** `pkg/localdrive/localdrive.go` (lines 486-493, 495-502)
**Dimension:** Correctness
**Finding:** `LocalDrive.Watch()` creates a channel and appends it to `d.watchers` under mutex. There is no `Unwatch()` method, no context cancellation, and no removal mechanism. When callers discard their watch channels, `d.watchers` retains them indefinitely. `emitEvent` will continue attempting non-blocking sends to dead channels, leaking memory and degrading performance.
**Suggestion:** Return an unregister closure or accept a `context.Context`:
```go
func (d *LocalDrive) Watch(ctx context.Context) <-chan WatchEvent
```
Start a goroutine that monitors `ctx.Done()` and removes the channel from `d.watchers`.

### [LOW] opts.Ctime ignored and overwritten with opts.Mtime in PutWithOpts
**File:** `pkg/localdrive/localdrive.go` (lines 211-214)
**Dimension:** Correctness
**Finding:** In `PutWithOpts`:
```go
if opts != nil && opts.Mtime > 0 {
    entry.Mtime = opts.Mtime
    entry.Ctime = opts.Mtime
}
```
If a caller explicitly specifies `opts.Ctime` along with `opts.Mtime`, `entry.Ctime` is overwritten with `opts.Mtime`, discarding the provided creation timestamp.
**Suggestion:** Set `entry.Ctime = opts.Ctime` if `opts.Ctime > 0`, falling back to `opts.Mtime` only if `opts.Ctime == 0`.

---

## pkg/mirrordrive

### [CRITICAL] Denial of service and crash on cyclic symlinks during mirror execution
**File:** `pkg/mirrordrive/mirror.go` (lines 94-95, 252-253)
**Dimension:** Correctness
**Finding:** In `Mirror` (line 94) and `Live` (line 252), processing items calls `data, entry, err := src.Get(item.Path)`. If `item.Path` is a cyclic symlink in either `hyperdrive` or `localdrive`, `src.Get` triggers an unrecoverable stack overflow panic that crashes the application.
**Suggestion:** Check `item.SrcEntry.LinkName != ""` before attempting `src.Get`. Handle symlinks via `dst.Symlink` rather than attempting to read bytes via `src.Get`.

### [HIGH] Symlinks are flattened into regular files during mirroring
**File:** `pkg/mirrordrive/mirror.go` (lines 15-22, 94-109)
**Dimension:** Architecture
**Finding:** The `Drive` interface in `mirror.go` does not include `Symlink(linkPath string, targetPath string) (*hyperdrive.Entry, error)`. Consequently, `Mirror` processes all files by calling `src.Get` and `dst.PutWithOpts`. If `item.Path` is a symlink, `src.Get` follows the link to read the target file's content, and `dst.PutWithOpts` writes a full duplicate file at the link path. This breaks symlink topology, wastes disk/core storage, and inflates content Hypercores.
**Suggestion:** Add `Symlink(linkPath, targetPath string) (*hyperdrive.Entry, error)` to the `Drive` interface. When `item.SrcEntry.LinkName != ""`, call `dst.Symlink(item.Path, item.SrcEntry.LinkName)` instead of `PutWithOpts`.

### [HIGH] ConcurrentPool is an unused facade implementation [INTEGRITY VIOLATION]
**File:** `pkg/mirrordrive/mirror.go` (lines 289-326)
**Dimension:** Architecture
**Finding:** `ConcurrentPool` defines a worker pool with `Submit` and `Close`. It has a standalone unit test in `mirror_test.go:230-249`. However, `ConcurrentPool` is NEVER referenced or used anywhere in `Mirror`, `Diff`, or `Live`. The mirror engine runs strictly sequentially on a single goroutine. The pool exists purely as a facade to give the impression of concurrent transfer capabilities without real implementation. Tagged as INTEGRITY VIOLATION.
**Suggestion:** Either integrate `ConcurrentPool` into `Mirror` to execute file transfers across concurrent worker goroutines with thread-safe stats aggregation and error collection, or remove the unused struct and its test.

### [HIGH] Memory exhaustion risk: entire files are buffered into memory during mirroring
**File:** `pkg/mirrordrive/mirror.go` (lines 94-109)
**Dimension:** Correctness
**Finding:** `Mirror` calls `data, entry, err := src.Get(item.Path)` followed by `dst.PutWithOpts(item.Path, data, fileOpts)`. This buffers the entire file contents in RAM as a single `[]byte`. Transferring large files (e.g. video assets, database snapshots, or multi-gigabyte ISOs) causes extreme memory spikes and out-of-memory (OOM) fatal crashes.
**Suggestion:** Use `src.CreateReadStream` and streaming writes (`io.Copy` to `dst.CreateWriteStream`) for files exceeding a threshold (e.g. > 1MB) to stream data chunk by chunk rather than loading the entire file into memory.

### [MEDIUM] Diff heuristic relies solely on size/mtime/exec without cryptographic content hash verification
**File:** `pkg/mirrordrive/mirror.go` (lines 189-198)
**Dimension:** Protocol
**Finding:** Line 189 decides whether a file needs update via:
`else if srcEntry.Size != dstEntry.Size || srcEntry.Mtime != dstEntry.Mtime || srcEntry.Executable != dstEntry.Executable`
If a file's content was modified but its timestamp was preserved or truncated (common across filesystems with coarse mtime granularity or during rsync), changes will be silently skipped. Conversely, if files have identical contents but different modification times, the entire file is unnecessarily re-transferred. No content hash comparison is supported.
**Suggestion:** Support an optional cryptographic hash check (or BLAKE2b/SHA256 checksum) in `Options` (e.g. `Opts.VerifyHash = true`), or compare Hypercore block root hashes when mirroring between Hyperdrives.

---

## pkg/hypertracker

### [CRITICAL] Hardcoded telemetry metrics and dummy implementations in Snapshot() [INTEGRITY VIOLATION]
**File:** `pkg/hypertracker/tracker.go` (lines 186, 208, 193-202)
**Dimension:** Protocol
**Finding:** Multiple telemetry metrics in `pkg/hypertracker` are hardcoded or dummy facades:
1. Line 208: `HolepunchSuccessPct: 100.0` is hardcoded to 100.0 without any telemetry measurement from the DHT or UDX subsystem.
2. Line 186: `PeersCount: len(ct.peersTracker)`. The `peersTracker` map is initialized in `TrackCore` but never updated anywhere in the codebase. As a result, `PeersCount` in `CoreMetrics` is a facade that always returns 0.
3. Lines 193-202: In `PeerMetrics`, `RemoteKeyHex` is formatted from `pt.remoteKey`, which is never initialized in `RecordPeerActivity`. It outputs 64 hex zeroes (`0000...`). Similarly, `isInitiator`, `blocksShared`, and `latencyRTT` are never set or tracked.
This creates a false impression of full peer telemetry. Tagged as INTEGRITY VIOLATION.
**Suggestion:** Wire real holepunch events from `pkg/hyperdht` and `pkg/hyperswarm` into tracker metrics instead of hardcoding 100.0. Provide `RecordPeerConnection(coreKey, peerKey [32]byte, addr string, isInitiator bool, latency time.Duration)` to populate peer metrics accurately, or clearly document unsupported fields and omit them from the serialized JSON rather than emitting fake zero values.

### [HIGH] Memory leak and GC allocation churn in RollingRate.pruneLocked
**File:** `pkg/hypertracker/rolling.go` (lines 33-51)
**Dimension:** Correctness
**Finding:** In `RollingRate.Add(n uint64)`, samples are appended to `r.samples` and pruned via `r.samples = r.samples[idx:]`. In Go, slicing off the front does not reclaim the backing array capacity. As new elements are appended, capacity is repeatedly exhausted, forcing continuous reallocations and GC sweeps. Under high network traffic (thousands of packets/sec), this creates severe heap churn.
**Suggestion:** Implement a fixed-size circular ring buffer (e.g. `[64]rateSample` with head/tail indices) or a bucketed rolling window (e.g. 5 one-second buckets) that updates in O(1) time and requires zero heap allocations in steady state.

### [MEDIUM] Artificial clamping of short burst durations in RollingRate.Rate()
**File:** `pkg/hypertracker/rolling.go` (lines 74-76)
**Dimension:** Correctness
**Finding:** In `RollingRate.Rate()`:
```go
dur := now.Sub(r.samples[0].timestamp).Seconds()
if dur <= 0.001 {
    dur = 1.0
}
return float64(totalBytes) / dur
```
If two samples arrive within 1 millisecond of each other (e.g. 100KB across 0.5ms), `dur` is overridden to `1.0` second. The rate is calculated as 100 KB/s instead of the true 200 MB/s—an error of 2,000x.
**Suggestion:** If `dur < 0.001`, use the configured window duration `r.window.Seconds()` as the divisor, or use `math.Max(dur, 0.0001)` to calculate true instantaneous throughput.

### [MEDIUM] Unbounded growth of Tracker.peers map over time
**File:** `pkg/hypertracker/tracker.go` (lines 50, 128-147)
**Dimension:** Correctness
**Finding:** `Tracker.peers` is a map keyed by `remoteAddr string`. In `RecordPeerActivity`, new entries are added whenever an unknown address is encountered. There is no `RecordPeerDisconnect` or cleanup mechanism. In long-running nodes that connect to hundreds of transient peers across the swarm, `t.peers` grows monotonically without bound, causing both a memory leak and inaccurate `ActivePeersCount` in `SwarmMetrics`.
**Suggestion:** Add `RecordPeerDisconnect(remoteAddr string)` or an eviction timer based on `time.Since(lastActivity) > timeout` to prune stale peer entries.

### [LOW] Naming inconsistency between UploadRateFormatted and DownloadRateFormat
**File:** `pkg/hypertracker/metrics.go` (lines 19-20, 56-57)
**Dimension:** Style
**Finding:** In `CoreMetrics` and `TelemetrySnapshot`, the upload rate string field is named `UploadRateFormatted`, but the download rate string field is named `DownloadRateFormat` (missing the "ed" suffix).
**Suggestion:** Rename `DownloadRateFormat` to `DownloadRateFormatted` for consistency.

---

## pkg/policy

### [HIGH] SetMode does not validate mode parameter, leading to fail-open security bypass
**File:** `pkg/policy/policy.go` (lines 64-68, 75-86)
**Dimension:** Security
**Finding:** `SetMode(m Mode)` sets `p.mode = m` without calling `NormalizeMode` or validating that `m` is one of the valid modes (`ModeAllAllowed`, `ModeWhitelist`, `ModeBlacklist`). In `IsAllowed`:
```go
switch p.mode {
case ModeWhitelist: ...
case ModeBlacklist: ...
case ModeAllAllowed: fallthrough
default:
    return true
}
```
If an invalid, mistyped, or uninitialized mode (such as `"white-list"`, `"deny"`, or `"disabled"`) is passed to `SetMode`, the policy silently falls into `default: return true`—failing OPEN and allowing all replication traffic. In security gating, default behavior should fail closed.
**Suggestion:** Validate `m` in `SetMode` (returning an error if invalid), or change the `default:` branch in `IsAllowed` to return `false` (fail-closed) when the mode is unrecognized.

### [MEDIUM] Inconsistent whitelist precedence between config loading and runtime manipulation
**File:** `pkg/policy/config.go` (lines 117-121) and `pkg/policy/policy.go` (lines 75-86, 103-108)
**Dimension:** Correctness
**Finding:** When loading configuration via `ApplyConfig`, if a key is present in both `Whitelist` and `Blacklist`, the code explicitly applies whitelist precedence:
`if _, inWhite := whitelists[k]; inWhite { continue }`
However, at runtime, if a key is added to `whitelist` via `AddWhitelist` and later added to `blacklist` via `AddBlacklist`, both maps contain the key. If the policy is then set to `ModeBlacklist`, `IsAllowed` checks only `p.blacklist` and BLOCKS the peer, completely ignoring `p.whitelist`.
**Suggestion:** Either enforce whitelist precedence dynamically inside `IsAllowed`:
```go
case ModeBlacklist:
    if _, allowed := p.whitelist[nodePK]; allowed {
        return true
    }
    _, blocked := p.blacklist[nodePK]
    return !blocked
```
Or automatically remove the key from `blacklist` when `AddWhitelist` is called (and vice versa).

### [LOW] Missing test coverage for invalid modes, key parsing edge cases, and empty configs
**File:** `pkg/policy/policy_test.go`
**Dimension:** Tests
**Finding:** `policy_test.go` does not test `SetMode` with invalid mode strings, does not test `Clear()`, does not test `WhitelistKeys()` or `BlacklistKeys()`, and does not test `LoadConfigFile` with corrupted file paths or malformed JSON.
**Suggestion:** Add comprehensive unit tests covering invalid modes in `SetMode`, corrupted JSON in `LoadConfigFile`, and accessor methods.

---

## pkg/logger

### [HIGH] Error in one handler of MultiHandler aborts execution of subsequent handlers
**File:** `pkg/logger/logger.go` (lines 32-41)
**Dimension:** Correctness
**Finding:** In `MultiHandler.Handle(ctx context.Context, record slog.Record) error`:
```go
for _, h := range m.handlers {
    if h.Enabled(ctx, record.Level) {
        if err := h.Handle(ctx, record); err != nil {
            return err
        }
    }
}
```
If the file handler experiences an error (e.g. disk full, permission issue, or rotation failure), `Handle` immediately returns `err` without invoking the remaining handlers. Consequently, critical error logs will not be emitted to `consoleOut` (stderr/stdout) when file logging fails.
**Suggestion:** Collect errors into a multi-error or log handler failures to stderr, while ensuring that all enabled handlers in `m.handlers` are executed.

### [HIGH] CustomLogger circumvents standard slog structured logging and hardcodes stack caller depth
**File:** `pkg/logger/custom.go` (lines 32-61)
**Dimension:** Style
**Finding:**
1. Lines 40-41: `var pcs [4]uintptr; n := runtime.Callers(3, pcs[:])`. The buffer size of 4 frames is too small. If `CustomLogger` is called through standard helper wrappers, middleware, or closures, the actual caller frame is missed, resulting in `pc = 0` (losing source location attributes).
2. `CustomLogger` only provides printf-style formatting methods (`Debugf`, `Infof`, `Warnf`, `Errorf`). It does not support structured `slog.Attr` or key-value pairs (e.g. `Info(msg string, args ...any)` or `With(...)`), nullifying the benefits of Go 1.21 `slog`.
**Suggestion:** Expand the PC buffer to at least 16 frames (`var pcs [16]uintptr`). Add standard structured logging methods (`Info`, `Debug`, `Warn`, `Error`) taking `(msg string, args ...any)` that propagate `slog.Attr` to the underlying handler.

### [MEDIUM] Timestamp collision risk and platform-dependent file locking in LogRotator.rotate()
**File:** `pkg/logger/rotator.go` (lines 99-109)
**Dimension:** Correctness
**Finding:** `timestamp := time.Now().Format("20060102-150405.000")`. In high-throughput logging environments where rotations occur within the same millisecond, `backupPath` will collide. On Windows, `os.Rename` fails if the target file exists, aborting rotation. On Unix, it silently overwrites the previous backup, losing log history.
**Suggestion:** Append a monotonic rotation counter or random hex suffix if `backupPath` already exists (e.g., `backupName := fmt.Sprintf("%s.%s.%d%s", base, timestamp, counter, ext)`).

### [LOW] Unconditional process-wide mutation via slog.SetDefault(l) in library Init
**File:** `pkg/logger/logger.go` (line 137)
**Dimension:** Style
**Finding:** In `logger.Init`, `slog.SetDefault(l)` is called unconditionally. When `go-pear` packages are imported by external tools or applications, calling `logger.Init` mutates the global default logger of the entire Go runtime process.
**Suggestion:** Document this side-effect, or provide an option `cfg.SetAsDefault = true` so callers can opt-in to replacing the standard library default logger.
