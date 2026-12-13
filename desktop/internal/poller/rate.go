package poller

import (
	"sync"
	"time"
)

// RatePoint is one throughput sample in bits per second. Gap marks a break in
// polling (window hidden, box unreachable) so charts do not draw across it.
type RatePoint struct {
	At  time.Time
	Rx  float64
	Tx  float64
	Gap bool
}

// RateTracker turns cumulative byte counters into a rolling throughput series.
type RateTracker struct {
	mu     sync.Mutex
	window time.Duration
	maxGap time.Duration

	has        bool
	lastAt     time.Time
	lastRx     uint64
	lastTx     uint64
	points     []RatePoint
	totalRx    uint64
	totalTx    uint64
	lastPoint  RatePoint
	hasCurrent bool
}

// NewRateTracker keeps window worth of points. Two samples further apart than
// maxGap produce a Gap point instead of one averaged rate.
func NewRateTracker(window, maxGap time.Duration) *RateTracker {
	return &RateTracker{window: window, maxGap: maxGap}
}

// Add records cumulative counters read at at. It returns the new point, or
// false when no rate could be computed (first sample, counter reset, gap).
func (r *RateTracker) Add(at time.Time, rxBytes, txBytes uint64) (RatePoint, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	defer r.trim(at)
	r.totalRx, r.totalTx = rxBytes, txBytes

	prevAt, prevRx, prevTx, had := r.lastAt, r.lastRx, r.lastTx, r.has
	r.lastAt, r.lastRx, r.lastTx, r.has = at, rxBytes, txBytes, true
	if !had {
		return RatePoint{}, false
	}
	dt := at.Sub(prevAt)
	if dt <= 0 {
		return RatePoint{}, false
	}
	if dt > r.maxGap {
		r.markGapLocked(prevAt.Add(time.Millisecond))
		return RatePoint{}, false
	}
	if rxBytes < prevRx || txBytes < prevTx {
		// Counters went backwards: the box rebooted or the WAN session restarted.
		r.hasCurrent = false
		return RatePoint{}, false
	}
	sec := dt.Seconds()
	p := RatePoint{
		At: at,
		Rx: float64(rxBytes-prevRx) * 8 / sec,
		Tx: float64(txBytes-prevTx) * 8 / sec,
	}
	r.points = append(r.points, p)
	r.lastPoint, r.hasCurrent = p, true
	return p, true
}

// MarkGap records a break, for example when polling pauses, and forgets the
// last counters so the next sample does not average across the pause.
func (r *RateTracker) MarkGap(at time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.has {
		r.markGapLocked(at)
	}
	r.has = false
	r.hasCurrent = false
}

func (r *RateTracker) markGapLocked(at time.Time) {
	if n := len(r.points); n > 0 && r.points[n-1].Gap {
		return
	}
	if len(r.points) > 0 {
		r.points = append(r.points, RatePoint{At: at, Gap: true})
	}
}

func (r *RateTracker) trim(now time.Time) {
	cut := now.Add(-r.window)
	i := 0
	for i < len(r.points) && r.points[i].At.Before(cut) {
		i++
	}
	if i > 0 {
		r.points = append(r.points[:0], r.points[i:]...)
	}
	for len(r.points) > 0 && r.points[0].Gap {
		r.points = r.points[1:]
	}
}

// Snapshot returns a copy of the series, the latest rate (if current) and the
// last cumulative counters.
func (r *RateTracker) Snapshot() (points []RatePoint, current RatePoint, hasCurrent bool, totalRx, totalTx uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]RatePoint(nil), r.points...), r.lastPoint, r.hasCurrent, r.totalRx, r.totalTx
}
