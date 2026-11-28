package hyperdrive

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"go-pear/pkg/corestore"
	"go-pear/pkg/hyperbee"
	"go-pear/pkg/hypercore"
)

var (
	// ErrFileNotFound is returned when requesting a path that does not exist.
	ErrFileNotFound = errors.New("hyperdrive: file not found")
	// ErrIsDirectory is returned when attempting file read on a directory prefix.
	ErrIsDirectory = errors.New("hyperdrive: path is a directory")
	// ErrIsSymlink is returned when a path resolves to a symlink.
	ErrIsSymlink = errors.New("hyperdrive: path is a symlink")
	// ErrSymlinkLoop is returned when a cyclic symlink loop is encountered.
	ErrSymlinkLoop = errors.New("hyperdrive: symlink loop detected")
)

const maxSymlinkHops = 32

// FileOptions configures optional metadata for file writes.
type FileOptions struct {
	Executable bool
	Metadata   []byte
	Mtime      int64
	Ctime      int64
}

// Drive implements the Hyperdrive POSIX-like virtual file system over Hyperbee and Hyperblobs.
type Drive struct {
	mu           sync.RWMutex
	db           *hyperbee.Hyperbee
	blobs        *Hyperblobs
	key          [32]byte
	discoveryKey [32]byte
	store        *corestore.Corestore
}

// NewDrive creates an in-memory Hyperdrive with freshly generated random keypair.
func NewDrive() (*Drive, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate drive keypair: %w", err)
	}

	dbKp := &hypercore.KeyPair{PublicKey: [32]byte(pub), SecretKey: [64]byte(priv)}
	dbCore := hypercore.New(dbKp, nil)
	db, err := hyperbee.New(dbCore, hyperbee.Options{})
	if err != nil {
		return nil, fmt.Errorf("failed to init metadata hyperbee: %w", err)
	}

	bPub, bPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate blobs keypair: %w", err)
	}
	blobsKp := &hypercore.KeyPair{PublicKey: [32]byte(bPub), SecretKey: [64]byte(bPriv)}
	blobsCore := hypercore.New(blobsKp, nil)
	blobs := NewHyperblobs(blobsCore, DefaultBlockSize)

	var key [32]byte
	copy(key[:], pub)
	discKey := hypercore.DiscoveryKey(key)

	return &Drive{
		db:           db,
		blobs:        blobs,
		key:          key,
		discoveryKey: discKey,
	}, nil
}

// NewDriveWithCores initializes a Drive from existing db and blobs Hypercore instances.
func NewDriveWithCores(dbCore *hypercore.Hypercore, blobsCore *hypercore.Hypercore) (*Drive, error) {
	if dbCore == nil || blobsCore == nil {
		return nil, errors.New("hyperdrive: dbCore and blobsCore must not be nil")
	}

	db, err := hyperbee.New(dbCore, hyperbee.Options{})
	if err != nil {
		return nil, fmt.Errorf("failed to init hyperbee: %w", err)
	}

	blobs := NewHyperblobs(blobsCore, DefaultBlockSize)

	return &Drive{
		db:           db,
		blobs:        blobs,
		key:          dbCore.Key,
		discoveryKey: dbCore.DiscoveryKey,
	}, nil
}

// NewFromCorestore initializes a Hyperdrive using namespaced sessions from a Corestore instance.
func NewFromCorestore(store *corestore.Corestore, primaryKey ed25519.PublicKey) (*Drive, error) {
	if store == nil {
		return nil, errors.New("hyperdrive: store cannot be nil")
	}

	var driveSeed [32]byte
	if len(primaryKey) == 32 {
		copy(driveSeed[:], primaryKey)
	} else {
		if _, err := rand.Read(driveSeed[:]); err != nil {
			return nil, err
		}
	}

	driveSession := store.Session(corestore.SessionOptions{
		Namespace: append([]byte("hyperdrive/"), driveSeed[:]...),
	})

	dbCore, err := driveSession.Get(corestore.GetOptions{
		Name: "db",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to load db core from corestore: %w", err)
	}

	blobsCore, err := driveSession.Get(corestore.GetOptions{
		Name: "blobs",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to load blobs core from corestore: %w", err)
	}

	drive, err := NewDriveWithCores(dbCore, blobsCore)
	if err != nil {
		return nil, err
	}
	drive.store = store
	return drive, nil
}

// Key returns the 32-byte public key of the metadata db.
func (d *Drive) Key() [32]byte {
	return d.key
}

// DiscoveryKey returns the 32-byte network discovery key of the metadata db.
func (d *Drive) DiscoveryKey() [32]byte {
	return d.discoveryKey
}

// DB returns the underlying Hyperbee metadata database.
func (d *Drive) DB() *hyperbee.Hyperbee {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.db
}

// Blobs returns the underlying Hyperblobs content storage.
func (d *Drive) Blobs() *Hyperblobs {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.blobs
}

// Version returns the current metadata version.
func (d *Drive) Version() uint64 {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.db.Version()
}

// Put writes file content with optional executable flag into the drive.
func (d *Drive) Put(filePath string, content []byte, executable bool) (*Entry, error) {
	return d.PutWithOpts(filePath, content, &FileOptions{
		Executable: executable,
		Mtime:      time.Now().Unix(),
		Ctime:      time.Now().Unix(),
	})
}

// PutWithOpts writes file content into Hyperblobs and records its metadata Entry in Hyperbee.
func (d *Drive) PutWithOpts(filePath string, content []byte, opts *FileOptions) (*Entry, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	normPath := NormalizePath(filePath)
	if opts == nil {
		opts = &FileOptions{
			Mtime: time.Now().Unix(),
			Ctime: time.Now().Unix(),
		}
	}
	if opts.Mtime == 0 {
		opts.Mtime = time.Now().Unix()
	}
	if opts.Ctime == 0 {
		opts.Ctime = opts.Mtime
	}

	blobDesc, err := d.blobs.Put(content)
	if err != nil {
		return nil, fmt.Errorf("failed to write content blob: %w", err)
	}

	entry := &Entry{
		Path:        normPath,
		Executable:  opts.Executable,
		Blob:        blobDesc,
		Metadata:    opts.Metadata,
		Mtime:       opts.Mtime,
		Ctime:       opts.Ctime,
		Size:        blobDesc.ByteLength,
		Blocks:      blobDesc.BlockLength,
		BlockOffset: blobDesc.BlockOffset,
	}

	data, err := EncodeEntry(entry)
	if err != nil {
		return nil, fmt.Errorf("failed to encode metadata entry: %w", err)
	}

	if _, err := d.db.Put([]byte(normPath), data); err != nil {
		return nil, fmt.Errorf("failed to index entry in hyperbee: %w", err)
	}

	return entry, nil
}

// Symlink creates a symbolic link pointing from linkPath to targetPath.
func (d *Drive) Symlink(linkPath string, targetPath string) (*Entry, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	normLink := NormalizePath(linkPath)
	normTarget := NormalizePath(targetPath)
	now := time.Now().Unix()

	entry := &Entry{
		Path:     normLink,
		LinkName: normTarget,
		Mtime:    now,
		Ctime:    now,
	}

	data, err := EncodeEntry(entry)
	if err != nil {
		return nil, fmt.Errorf("failed to encode symlink entry: %w", err)
	}

	if _, err := d.db.Put([]byte(normLink), data); err != nil {
		return nil, fmt.Errorf("failed to save symlink in hyperbee: %w", err)
	}

	return entry, nil
}

// Get retrieves the full file bytes and metadata entry by path.
func (d *Drive) Get(filePath string) ([]byte, *Entry, error) {
	return d.getWithDepth(filePath, 0, make(map[string]bool))
}

func (d *Drive) getWithDepth(filePath string, depth int, visited map[string]bool) ([]byte, *Entry, error) {
	if depth > maxSymlinkHops {
		return nil, nil, ErrSymlinkLoop
	}
	if visited[filePath] {
		return nil, nil, ErrSymlinkLoop
	}
	visited[filePath] = true

	entry, err := d.Stat(filePath)
	if err != nil {
		return nil, nil, err
	}

	if entry.LinkName != "" {
		return d.getWithDepth(entry.LinkName, depth+1, visited)
	}

	if entry.Blob == nil {
		return []byte{}, entry, nil
	}

	data, err := d.blobs.Get(entry.Blob)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to fetch blob for %s: %w", filePath, err)
	}

	return data, entry, nil
}

// Stat retrieves the file metadata Entry without reading blob data.
func (d *Drive) Stat(filePath string) (*Entry, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	normPath := NormalizePath(filePath)
	kv, err := d.db.Get([]byte(normPath))
	if err != nil {
		if errors.Is(err, hyperbee.ErrKeyNotFound) {
			return nil, ErrFileNotFound
		}
		return nil, err
	}
	if kv == nil || kv.Value == nil {
		return nil, ErrFileNotFound
	}

	entry, err := DecodeEntry(kv.Value)
	if err != nil {
		return nil, fmt.Errorf("corrupt entry metadata at %s: %w", normPath, err)
	}

	return entry, nil
}

// Del removes a file or symlink entry from the metadata index.
func (d *Drive) Del(filePath string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	normPath := NormalizePath(filePath)
	// Verify existence
	kv, err := d.db.Get([]byte(normPath))
	if err != nil {
		if errors.Is(err, hyperbee.ErrKeyNotFound) {
			return ErrFileNotFound
		}
		return err
	}
	if kv == nil || kv.Value == nil {
		return ErrFileNotFound
	}

	_, err = d.db.Del([]byte(normPath))
	return err
}

// List returns all entries whose path matches the specified directory prefix.
func (d *Drive) List(prefix string) ([]*Entry, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	normPrefix := NormalizePath(prefix)
	if normPrefix == "/" {
		normPrefix = ""
	}

	var results []*Entry
	it := d.db.CreateReadStream(hyperbee.RangeOptions{})
	for it.HasNext() {
		kv := it.Next()
		if kv == nil || len(kv.Value) == 0 {
			continue
		}
		entry, err := DecodeEntry(kv.Value)
		if err != nil {
			continue
		}
		if normPrefix == "" || strings.HasPrefix(entry.Path, normPrefix) {
			results = append(results, entry)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Path < results[j].Path
	})

	return results, nil
}

// ReadDir returns the immediate entries in the given directory path.
func (d *Drive) ReadDir(dirPath string) ([]*Entry, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	normDir := NormalizePath(dirPath)
	if normDir != "/" {
		normDir = strings.TrimSuffix(normDir, "/") + "/"
	}

	var results []*Entry
	seen := make(map[string]bool)

	it := d.db.CreateReadStream(hyperbee.RangeOptions{})
	for it.HasNext() {
		kv := it.Next()
		if kv == nil || len(kv.Value) == 0 {
			continue
		}
		entry, err := DecodeEntry(kv.Value)
		if err != nil {
			continue
		}

		p := entry.Path
		if normDir == "/" {
			if strings.HasPrefix(p, "/") {
				parts := strings.Split(strings.TrimPrefix(p, "/"), "/")
				if len(parts) > 0 && !seen[parts[0]] {
					seen[parts[0]] = true
					results = append(results, entry)
				}
			}
		} else if strings.HasPrefix(p, normDir) {
			rel := strings.TrimPrefix(p, normDir)
			parts := strings.Split(rel, "/")
			if len(parts) > 0 && !seen[parts[0]] {
				seen[parts[0]] = true
				results = append(results, entry)
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Path < results[j].Path
	})

	return results, nil
}

// CreateReadStream returns a streaming io.ReadCloser for the given file path.
func (d *Drive) CreateReadStream(filePath string) (io.ReadCloser, *Entry, error) {
	return d.createReadStreamWithDepth(filePath, 0, make(map[string]bool))
}

func (d *Drive) createReadStreamWithDepth(filePath string, depth int, visited map[string]bool) (io.ReadCloser, *Entry, error) {
	if depth > maxSymlinkHops {
		return nil, nil, ErrSymlinkLoop
	}
	if visited[filePath] {
		return nil, nil, ErrSymlinkLoop
	}
	visited[filePath] = true

	entry, err := d.Stat(filePath)
	if err != nil {
		return nil, nil, err
	}
	if entry.LinkName != "" {
		return d.createReadStreamWithDepth(entry.LinkName, depth+1, visited)
	}
	if entry.Blob == nil {
		return io.NopCloser(strings.NewReader("")), entry, nil
	}

	return d.blobs.CreateReadStream(entry.Blob), entry, nil
}

// DriveWriteStream provides an io.WriteCloser that streams file data into Hyperblobs and indexes the file in Hyperbee on close.
type DriveWriteStream struct {
	drive    *Drive
	filePath string
	opts     *FileOptions
	writer   *BlobWriteStream
	closed   bool
	mu       sync.Mutex
}

// CreateWriteStream creates a streaming writer for inserting large files into Hyperdrive.
func (d *Drive) CreateWriteStream(filePath string, opts *FileOptions) (*DriveWriteStream, error) {
	if opts == nil {
		opts = &FileOptions{
			Mtime: time.Now().Unix(),
			Ctime: time.Now().Unix(),
		}
	}
	if opts.Mtime == 0 {
		opts.Mtime = time.Now().Unix()
	}
	if opts.Ctime == 0 {
		opts.Ctime = opts.Mtime
	}

	normPath := NormalizePath(filePath)
	writer := d.blobs.CreateWriteStream()

	return &DriveWriteStream{
		drive:    d,
		filePath: normPath,
		opts:     opts,
		writer:   writer,
	}, nil
}

func (w *DriveWriteStream) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return 0, io.ErrClosedPipe
	}
	return w.writer.Write(p)
}

// Close finalizes the blob write stream and indexes the entry in the metadata Hyperbee.
func (w *DriveWriteStream) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return nil
	}
	w.closed = true

	if err := w.writer.Close(); err != nil {
		return fmt.Errorf("failed to close blob stream: %w", err)
	}

	blobDesc := w.writer.Descriptor()
	entry := &Entry{
		Path:        w.filePath,
		Executable:  w.opts.Executable,
		Blob:        blobDesc,
		Metadata:    w.opts.Metadata,
		Mtime:       w.opts.Mtime,
		Ctime:       w.opts.Ctime,
		Size:        blobDesc.ByteLength,
		Blocks:      blobDesc.BlockLength,
		BlockOffset: blobDesc.BlockOffset,
	}

	data, err := EncodeEntry(entry)
	if err != nil {
		return fmt.Errorf("failed to encode metadata entry: %w", err)
	}

	w.drive.mu.Lock()
	defer w.drive.mu.Unlock()

	if _, err := w.drive.db.Put([]byte(w.filePath), data); err != nil {
		return fmt.Errorf("failed to save entry in hyperbee: %w", err)
	}

	return nil
}

// Checkout creates a historic snapshot view of the Drive at the specified metadata version.
func (d *Drive) Checkout(version uint64) (*Drive, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	subDB, err := d.db.Checkout(version)
	if err != nil {
		return nil, err
	}
	return &Drive{
		db:           subDB,
		blobs:        d.blobs,
		key:          d.key,
		discoveryKey: d.discoveryKey,
		store:        d.store,
	}, nil
}

// MetadataRoots returns peak root hashes of the metadata Hypercore for compatibility.
func (d *Drive) MetadataRoots() []*hypercore.Node {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.db.Core().Tree.Roots()
}

// ContentRoots returns peak root hashes of the blobs Hypercore for compatibility.
func (d *Drive) ContentRoots() []*hypercore.Node {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.blobs.Core().Tree.Roots()
}
