package hyperdrive

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
	"testing"

	"go-pear/pkg/compactenc"
	"go-pear/pkg/corestore"
	"go-pear/pkg/hypercore"
)

func TestPathNormalization(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"", "/"},
		{".", "/"},
		{"index.html", "/index.html"},
		{"/index.html", "/index.html"},
		{"assets/logo.png", "/assets/logo.png"},
		{"/assets/css/style.css", "/assets/css/style.css"},
		{"assets/../index.html", "/index.html"},
	}

	for _, tc := range testCases {
		res := NormalizePath(tc.input)
		if res != tc.expected {
			t.Errorf("NormalizePath(%q): expected %q, got %q", tc.input, tc.expected, res)
		}
	}
}

func TestBlobDescriptorEncoding(t *testing.T) {
	desc := &BlobDescriptor{
		BlockOffset: 12,
		BlockLength: 4,
		ByteOffset:  100,
		ByteLength:  250000,
	}

	sz := PreencodeBlobDescriptor(desc)
	state := compactenc.NewAllocatedState(sz)
	if err := EncodeBlobDescriptor(state, desc); err != nil {
		t.Fatalf("EncodeBlobDescriptor failed: %v", err)
	}

	decodeState := compactenc.NewState(state.Bytes())
	decoded, err := DecodeBlobDescriptor(decodeState)
	if err != nil {
		t.Fatalf("DecodeBlobDescriptor failed: %v", err)
	}

	if decoded.BlockOffset != desc.BlockOffset ||
		decoded.BlockLength != desc.BlockLength ||
		decoded.ByteOffset != desc.ByteOffset ||
		decoded.ByteLength != desc.ByteLength {
		t.Errorf("decoded descriptor mismatch: %+v vs %+v", decoded, desc)
	}
}

func TestEntryEncodeDecode(t *testing.T) {
	entry := &Entry{
		Path:       "/src/main.js",
		Executable: true,
		Blob: &BlobDescriptor{
			BlockOffset: 10,
			BlockLength: 2,
			ByteOffset:  0,
			ByteLength:  1024,
		},
		Metadata: []byte("custom-meta-bytes"),
		Mtime:    1700000000,
		Ctime:    1700000100,
	}

	data, err := EncodeEntry(entry)
	if err != nil {
		t.Fatalf("EncodeEntry failed: %v", err)
	}

	decoded, err := DecodeEntry(data)
	if err != nil {
		t.Fatalf("DecodeEntry failed: %v", err)
	}

	if decoded.Path != entry.Path ||
		decoded.Executable != entry.Executable ||
		decoded.Blob == nil ||
		decoded.Blob.BlockOffset != entry.Blob.BlockOffset ||
		decoded.Blob.ByteLength != entry.Blob.ByteLength ||
		!bytes.Equal(decoded.Metadata, entry.Metadata) ||
		decoded.Mtime != entry.Mtime ||
		decoded.Ctime != entry.Ctime ||
		decoded.Size != entry.Blob.ByteLength {
		t.Errorf("decoded entry mismatch:\nexpected: %+v\ngot:      %+v", entry, decoded)
	}

	// Test Symlink Entry
	symEntry := &Entry{
		Path:     "/sym/link.js",
		LinkName: "/src/main.js",
		Mtime:    1700000200,
		Ctime:    1700000200,
	}
	symData, err := EncodeEntry(symEntry)
	if err != nil {
		t.Fatalf("EncodeEntry symlink failed: %v", err)
	}
	decodedSym, err := DecodeEntry(symData)
	if err != nil {
		t.Fatalf("DecodeEntry symlink failed: %v", err)
	}
	if decodedSym.LinkName != symEntry.LinkName || decodedSym.Path != symEntry.Path {
		t.Errorf("decoded symlink mismatch: %+v", decodedSym)
	}
}

func TestHyperblobsChunkingAndStreams(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	core := hypercore.New(&hypercore.KeyPair{PublicKey: [32]byte(pub), SecretKey: [64]byte(priv)}, nil)
	blobs := NewHyperblobs(core, 1024) // 1KB blocks for testing

	// 1. Empty blob
	emptyDesc, err := blobs.Put([]byte{})
	if err != nil {
		t.Fatalf("Put empty blob failed: %v", err)
	}
	if emptyDesc.ByteLength != 0 || emptyDesc.BlockLength != 1 {
		t.Errorf("unexpected empty blob descriptor: %+v", emptyDesc)
	}
	gotEmpty, err := blobs.Get(emptyDesc)
	if err != nil || len(gotEmpty) != 0 {
		t.Errorf("failed to get empty blob: %v, len=%d", err, len(gotEmpty))
	}

	// 2. Multi-block blob (3.5KB -> 4 blocks)
	payload := make([]byte, 3500)
	for i := range payload {
		payload[i] = byte(i % 251)
	}
	desc, err := blobs.Put(payload)
	if err != nil {
		t.Fatalf("Put payload failed: %v", err)
	}
	if desc.ByteLength != 3500 || desc.BlockLength != 4 {
		t.Errorf("expected 4 blocks for 3500 bytes, got %d", desc.BlockLength)
	}

	gotData, err := blobs.Get(desc)
	if err != nil {
		t.Fatalf("Get payload failed: %v", err)
	}
	if !bytes.Equal(gotData, payload) {
		t.Errorf("payload content mismatch")
	}

	// 3. Streaming Read
	rStream := blobs.CreateReadStream(desc)
	streamBuf := new(bytes.Buffer)
	n, err := io.Copy(streamBuf, rStream)
	if err != nil {
		t.Fatalf("streaming read failed: %v", err)
	}
	if uint64(n) != desc.ByteLength || !bytes.Equal(streamBuf.Bytes(), payload) {
		t.Errorf("stream read data mismatch: read %d bytes", n)
	}
	_ = rStream.Close()

	// 4. Streaming Write
	wStream := blobs.CreateWriteStream()
	if _, err := wStream.Write(payload[:1500]); err != nil {
		t.Fatalf("write stream part 1 failed: %v", err)
	}
	if _, err := wStream.Write(payload[1500:]); err != nil {
		t.Fatalf("write stream part 2 failed: %v", err)
	}
	if err := wStream.Close(); err != nil {
		t.Fatalf("write stream close failed: %v", err)
	}
	wDesc := wStream.Descriptor()
	if wDesc == nil || wDesc.ByteLength != 3500 {
		t.Fatalf("invalid stream descriptor: %+v", wDesc)
	}
	gotStreamData, err := blobs.Get(wDesc)
	if err != nil || !bytes.Equal(gotStreamData, payload) {
		t.Errorf("retrieved streaming write data mismatch")
	}
}

func TestDriveOperationsAndVFS(t *testing.T) {
	drive, err := NewDrive()
	if err != nil {
		t.Fatalf("NewDrive failed: %v", err)
	}

	// 1. Put and Get small file
	fileData := []byte("<!DOCTYPE html><html><body><h1>Hello Pear</h1></body></html>")
	entry, err := drive.Put("/index.html", fileData, false)
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if entry.Size != uint64(len(fileData)) || entry.Blocks != 1 {
		t.Errorf("unexpected entry metadata: size=%d, blocks=%d", entry.Size, entry.Blocks)
	}

	gotData, gotEntry, err := drive.Get("/index.html")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !bytes.Equal(gotData, fileData) || gotEntry.Path != "/index.html" {
		t.Errorf("retrieved data mismatch: %q", gotData)
	}

	// 2. Put and Get large multi-block file (150KB)
	largeData := make([]byte, 150*1024)
	for i := range largeData {
		largeData[i] = byte(i % 251)
	}
	largeEntry, err := drive.Put("/data/large.bin", largeData, false)
	if err != nil {
		t.Fatalf("Put large failed: %v", err)
	}
	if largeEntry.Blocks != 3 { // 64KB + 64KB + 22KB
		t.Errorf("expected 3 blocks for 150KB, got %d", largeEntry.Blocks)
	}

	gotLarge, _, err := drive.Get("/data/large.bin")
	if err != nil {
		t.Fatalf("Get large failed: %v", err)
	}
	if !bytes.Equal(gotLarge, largeData) {
		t.Errorf("large data content mismatch")
	}

	// 3. Put Empty file
	emptyEntry, err := drive.Put("/empty.txt", []byte{}, false)
	if err != nil {
		t.Fatalf("Put empty failed: %v", err)
	}
	gotEmpty, _, err := drive.Get("/empty.txt")
	if err != nil || len(gotEmpty) != 0 || emptyEntry.Size != 0 {
		t.Errorf("empty file handling failed: %v", err)
	}

	// 4. Stat
	st, err := drive.Stat("/index.html")
	if err != nil || st.Size != uint64(len(fileData)) {
		t.Errorf("Stat failed: %v", err)
	}

	// 5. Symlink
	_, err = drive.Symlink("/latest.html", "/index.html")
	if err != nil {
		t.Fatalf("Symlink failed: %v", err)
	}
	symData, _, err := drive.Get("/latest.html")
	if err != nil || !bytes.Equal(symData, fileData) {
		t.Errorf("Get via symlink failed: %v", err)
	}

	// 6. Streaming Drive Write
	streamWriter, err := drive.CreateWriteStream("/streamed.txt", &FileOptions{Executable: true})
	if err != nil {
		t.Fatalf("CreateWriteStream failed: %v", err)
	}
	if _, err := streamWriter.Write([]byte("chunk1 ")); err != nil {
		t.Fatalf("write chunk1 failed: %v", err)
	}
	if _, err := streamWriter.Write([]byte("chunk2")); err != nil {
		t.Fatalf("write chunk2 failed: %v", err)
	}
	if err := streamWriter.Close(); err != nil {
		t.Fatalf("streamWriter close failed: %v", err)
	}

	// Streaming Drive Read
	reader, rEntry, err := drive.CreateReadStream("/streamed.txt")
	if err != nil {
		t.Fatalf("CreateReadStream failed: %v", err)
	}
	readAll, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil || string(readAll) != "chunk1 chunk2" || !rEntry.Executable {
		t.Errorf("streaming read failed: %q, %v", string(readAll), err)
	}

	// 7. List and ReadDir
	_, _ = drive.Put("/data/config.json", []byte(`{"port":8080}`), false)
	_, _ = drive.Put("/src/app.js", []byte("console.log('hi')"), true)

	allList, err := drive.List("")
	if err != nil || len(allList) < 6 {
		t.Errorf("expected at least 6 files in root list, got %d (%v)", len(allList), err)
	}

	dirEntries, err := drive.ReadDir("/data")
	if err != nil || len(dirEntries) != 2 {
		t.Errorf("expected 2 files in /data readDir, got %d", len(dirEntries))
	}

	// 8. Delete
	if err := drive.Del("/empty.txt"); err != nil {
		t.Fatalf("Del failed: %v", err)
	}
	_, _, err = drive.Get("/empty.txt")
	if err != ErrFileNotFound {
		t.Errorf("expected ErrFileNotFound after deletion, got %v", err)
	}

	// 9. Historic Snapshot Checkout
	v := drive.Version()
	snapshot, err := drive.Checkout(v)
	if err != nil {
		t.Fatalf("Checkout failed: %v", err)
	}
	snapData, _, err := snapshot.Get("/index.html")
	if err != nil || !bytes.Equal(snapData, fileData) {
		t.Errorf("snapshot get failed: %v", err)
	}
}

func TestCorestoreIntegration(t *testing.T) {
	store, err := corestore.New(corestore.Options{Storage: t.TempDir()})
	if err != nil {
		t.Fatalf("corestore.New failed: %v", err)
	}

	primaryKey, err := corestore.GeneratePrimaryKey()
	if err != nil {
		t.Fatalf("GeneratePrimaryKey failed: %v", err)
	}
	drive, err := NewFromCorestore(store, primaryKey[:])
	if err != nil {
		t.Fatalf("NewFromCorestore failed: %v", err)
	}

	_, err = drive.Put("/test.txt", []byte("Corestore-backed Hyperdrive!"), false)
	if err != nil {
		t.Fatalf("Put into corestore-backed drive failed: %v", err)
	}

	data, _, err := drive.Get("/test.txt")
	if err != nil || string(data) != "Corestore-backed Hyperdrive!" {
		t.Errorf("retrieved data mismatch: %q, %v", string(data), err)
	}
}

func TestDirectoryStagingAndExtraction(t *testing.T) {
	srcDir, err := os.MkdirTemp("", "pear-src-*")
	if err != nil {
		t.Fatalf("MkdirTemp src failed: %v", err)
	}
	defer os.RemoveAll(srcDir)

	_ = os.WriteFile(filepath.Join(srcDir, "index.html"), []byte("<h1>App</h1>"), 0644)
	_ = os.MkdirAll(filepath.Join(srcDir, "bin"), 0755)
	_ = os.WriteFile(filepath.Join(srcDir, "bin", "run.sh"), []byte("#!/bin/sh\necho ok"), 0755)
	_ = os.MkdirAll(filepath.Join(srcDir, "sub"), 0755)
	_ = os.WriteFile(filepath.Join(srcDir, "sub", "style.css"), []byte("body { color: red; }"), 0644)

	drive, err := NewDrive()
	if err != nil {
		t.Fatalf("NewDrive failed: %v", err)
	}

	res, err := StageDirectory(srcDir, drive)
	if err != nil {
		t.Fatalf("StageDirectory failed: %v", err)
	}
	if res.FilesStaged != 2 { // index.html and sub/style.css (bin skipped)
		t.Errorf("expected 2 files staged (ignoring bin), got %d", res.FilesStaged)
	}

	destDir, err := os.MkdirTemp("", "pear-dest-*")
	if err != nil {
		t.Fatalf("MkdirTemp dest failed: %v", err)
	}
	defer os.RemoveAll(destDir)

	if err := ExtractDrive(drive, destDir); err != nil {
		t.Fatalf("ExtractDrive failed: %v", err)
	}

	idxContent, err := os.ReadFile(filepath.Join(destDir, "index.html"))
	if err != nil || string(idxContent) != "<h1>App</h1>" {
		t.Errorf("extracted index.html mismatch: %s, %v", string(idxContent), err)
	}

	cssContent, err := os.ReadFile(filepath.Join(destDir, "sub", "style.css"))
	if err != nil || string(cssContent) != "body { color: red; }" {
		t.Errorf("extracted sub/style.css mismatch: %s, %v", string(cssContent), err)
	}
}

func TestDecodeEntryErrors(t *testing.T) {
	_, err := DecodeEntry([]byte{})
	if err == nil {
		t.Errorf("expected error decoding empty entry")
	}

	d, _ := NewDrive()
	if err := d.Del("/nonexistent"); err != ErrFileNotFound {
		t.Errorf("expected ErrFileNotFound, got %v", err)
	}
	if _, err := d.Stat("/nonexistent"); err != ErrFileNotFound {
		t.Errorf("expected ErrFileNotFound for Stat, got %v", err)
	}
}
