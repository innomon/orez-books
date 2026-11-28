package hypertracker

import (
	"fmt"
	"sync"
	"time"
)

const ringBufferSize = 64

type rateSample struct {
	timestamp time.Time
	bytes     uint64
}

// RollingRate calculates instantaneous bandwidth throughput over a sliding time window
// using a zero-allocation fixed-size circular ring buffer.
type RollingRate struct {
	mu     sync.Mutex
	window time.Duration
	buffer [ringBufferSize]rateSample
	head   int
	count  int
}

// NewRollingRate creates a rolling rate tracker with specified window duration (default 5s).
func NewRollingRate(window time.Duration) *RollingRate {
	if window <= 0 {
		window = 5 * time.Second
	}
	return &RollingRate{
		window: window,
	}
}

// Add records transferred bytes at current time into the circular ring buffer.
func (r *RollingRate) Add(n uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	idx := (r.head + r.count) % ringBufferSize
	if r.count == ringBufferSize {
		// Overwrite oldest sample
		r.head = (r.head + 1) % ringBufferSize
	} else {
		r.count++
	}
	r.buffer[idx] = rateSample{timestamp: now, bytes: n}
	r.pruneLocked(now)
}

func (r *RollingRate) pruneLocked(now time.Time) {
	cutoff := now.Add(-r.window)
	for r.count > 0 {
		if r.buffer[r.head].timestamp.Before(cutoff) {
			r.head = (r.head + 1) % ringBufferSize
			r.count--
		} else {
			break
		}
	}
}

// Rate returns the average transfer speed in bytes per second over the active window.
func (r *RollingRate) Rate() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	r.pruneLocked(now)

	if r.count == 0 {
		return 0
	}
	if r.count == 1 {
		return float64(r.buffer[r.head].bytes)
	}

	var totalBytes uint64
	for i := 0; i < r.count; i++ {
		idx := (r.head + i) % ringBufferSize
		totalBytes += r.buffer[idx].bytes
	}

	oldest := r.buffer[r.head].timestamp
	dur := now.Sub(oldest).Seconds()
	if dur <= 0.001 {
		dur = r.window.Seconds()
		if dur <= 0 {
			dur = 1.0
		}
	}

	return float64(totalBytes) / dur
}

// FormatRate formats bytes per second into human-readable representation.
func FormatRate(bytesPerSec float64) string {
	if bytesPerSec >= 1024*1024*1024 {
		return fmt.Sprintf("%.2f GB/s", bytesPerSec/(1024*1024*1024))
	}
	if bytesPerSec >= 1024*1024 {
		return fmt.Sprintf("%.2f MB/s", bytesPerSec/(1024*1024))
	}
	if bytesPerSec >= 1024 {
		return fmt.Sprintf("%.2f KB/s", bytesPerSec/1024)
	}
	return fmt.Sprintf("%.0f B/s", bytesPerSec)
}

// FormatBytes formats a raw byte count into human-readable representation.
func FormatBytes(bytes uint64) string {
	b := float64(bytes)
	if b >= 1024*1024*1024 {
		return fmt.Sprintf("%.2f GB", b/(1024*1024*1024))
	}
	if b >= 1024*1024 {
		return fmt.Sprintf("%.2f MB", b/(1024*1024))
	}
	if b >= 1024 {
		return fmt.Sprintf("%.2f KB", b/1024)
	}
	return fmt.Sprintf("%d B", bytes)
}
