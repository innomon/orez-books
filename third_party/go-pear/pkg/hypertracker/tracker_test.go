package hypertracker

import (
	"context"
	"testing"
	"time"

	"go-pear/pkg/hypercore"
)

func TestRollingRateCalculations(t *testing.T) {
	rr := NewRollingRate(1 * time.Second)

	rr.Add(1024)
	time.Sleep(50 * time.Millisecond)
	rr.Add(1024)

	rate := rr.Rate()
	if rate <= 0 {
		t.Errorf("expected positive rate, got %f", rate)
	}

	formatted := FormatRate(rate)
	if formatted == "" {
		t.Errorf("expected formatted rate string")
	}

	if FormatBytes(1024*1024) != "1.00 MB" {
		t.Errorf("FormatBytes mismatch: %s", FormatBytes(1024*1024))
	}
}

func TestTrackerCoreMonitoringAndSnapshot(t *testing.T) {
	tr := New()

	core := hypercore.New(nil, nil)
	_, _ = core.Append([]byte("test block 1"))
	_, _ = core.Append([]byte("test block 2"))

	ct := tr.TrackCore(core)
	if ct == nil {
		t.Fatalf("failed to track core")
	}

	tr.RecordUpload(core.Key, 500)
	tr.RecordDownload(core.Key, 1200)
	tr.RecordPeerActivity("127.0.0.1:9000", 500, 1200)

	snap := tr.Snapshot()
	if snap == nil {
		t.Fatalf("snapshot is nil")
	}

	if snap.TotalBytesUploaded != 500 {
		t.Errorf("expected 500 bytes uploaded, got %d", snap.TotalBytesUploaded)
	}
	if snap.TotalBytesDownloaded != 1200 {
		t.Errorf("expected 1200 bytes downloaded, got %d", snap.TotalBytesDownloaded)
	}
	if len(snap.Cores) != 1 {
		t.Errorf("expected 1 core in snapshot, got %d", len(snap.Cores))
	}
	if len(snap.Peers) != 1 {
		t.Errorf("expected 1 peer in snapshot, got %d", len(snap.Peers))
	}
}

func TestTrackerSubscription(t *testing.T) {
	tr := New()
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	stream := tr.Subscribe(ctx, 50*time.Millisecond)

	count := 0
	for snap := range stream {
		if snap != nil {
			count++
		}
	}

	if count < 2 {
		t.Errorf("expected at least 2 snapshot events, got %d", count)
	}
}

func TestHolepunchMetrics(t *testing.T) {
	tr := New()

	snap := tr.Snapshot()
	if snap.Swarm.HolepunchSuccessPct != 0.0 {
		t.Errorf("expected 0.0 initially, got %f", snap.Swarm.HolepunchSuccessPct)
	}

	tr.RecordHolepunch(true)
	tr.RecordHolepunch(false)
	tr.RecordHolepunch(true)
	tr.RecordHolepunch(true)

	snap = tr.Snapshot()
	expectedPct := 75.0 // 3 out of 4
	if snap.Swarm.HolepunchSuccessPct != expectedPct {
		t.Errorf("expected %f, got %f", expectedPct, snap.Swarm.HolepunchSuccessPct)
	}
}

func TestRollingRateRingBufferWrap(t *testing.T) {
	rr := NewRollingRate(2 * time.Second)
	// Add more items than ring buffer capacity (64)
	for i := 0; i < 150; i++ {
		rr.Add(10)
	}
	rate := rr.Rate()
	if rate <= 0 {
		t.Errorf("expected positive rate after wrap, got %f", rate)
	}
}
