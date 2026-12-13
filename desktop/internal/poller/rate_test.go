package poller

import (
	"testing"
	"time"
)

func TestRateTrackerComputesBitsPerSecond(t *testing.T) {
	r := NewRateTracker(10*time.Minute, 20*time.Second)
	t0 := time.Unix(1_800_000_000, 0)
	if _, ok := r.Add(t0, 1_000, 500); ok {
		t.Fatal("first sample cannot produce a rate")
	}
	p, ok := r.Add(t0.Add(5*time.Second), 1_000+625_000, 500+62_500)
	if !ok {
		t.Fatal("want a rate")
	}
	// 625000 B * 8 / 5 s = 1 Mbit/s; 62500 B * 8 / 5 s = 100 kbit/s
	if p.Rx != 1_000_000 || p.Tx != 100_000 {
		t.Fatalf("point = %+v", p)
	}
	pts, cur, has, rx, tx := r.Snapshot()
	if len(pts) != 1 || !has || cur.Rx != 1_000_000 || rx != 626_000 || tx != 63_000 {
		t.Fatalf("snapshot = %v %+v %v %d %d", pts, cur, has, rx, tx)
	}
}

func TestRateTrackerSkipsCounterReset(t *testing.T) {
	r := NewRateTracker(10*time.Minute, 20*time.Second)
	t0 := time.Unix(1_800_000_000, 0)
	r.Add(t0, 5_000_000, 5_000_000)
	if _, ok := r.Add(t0.Add(5*time.Second), 100, 100); ok {
		t.Fatal("a counter reset must not produce a (huge or negative) rate")
	}
	p, ok := r.Add(t0.Add(10*time.Second), 100+5*1250, 100)
	if !ok || p.Rx != 10_000 || p.Tx != 0 {
		t.Fatalf("after reset point = %+v ok=%v", p, ok)
	}
}

func TestRateTrackerGapAndPause(t *testing.T) {
	r := NewRateTracker(10*time.Minute, 20*time.Second)
	t0 := time.Unix(1_800_000_000, 0)
	r.Add(t0, 0, 0)
	r.Add(t0.Add(5*time.Second), 1000, 1000)
	if _, ok := r.Add(t0.Add(90*time.Second), 9000, 9000); ok {
		t.Fatal("a sample after a long silence must not average across it")
	}
	pts, _, _, _, _ := r.Snapshot()
	if len(pts) != 2 || !pts[1].Gap {
		t.Fatalf("want a gap marker, got %+v", pts)
	}

	r.MarkGap(t0.Add(100 * time.Second))
	r.MarkGap(t0.Add(101 * time.Second))
	if _, ok := r.Add(t0.Add(200*time.Second), 20_000, 20_000); ok {
		t.Fatal("first sample after MarkGap must only re-seed the counters")
	}
	if p, ok := r.Add(t0.Add(205*time.Second), 20_000+625, 20_000); !ok || p.Rx != 1000 {
		t.Fatalf("point = %+v %v", p, ok)
	}
	pts, _, _, _, _ = r.Snapshot()
	gaps := 0
	for _, p := range pts {
		if p.Gap {
			gaps++
		}
	}
	if gaps != 1 {
		t.Fatalf("consecutive gaps must collapse: %+v", pts)
	}
}

func TestRateTrackerTrimsWindow(t *testing.T) {
	r := NewRateTracker(time.Minute, 20*time.Second)
	t0 := time.Unix(1_800_000_000, 0)
	var rx uint64
	for i := range 40 { // 40 samples, 5 s apart = 200 s
		rx += 1000
		r.Add(t0.Add(time.Duration(i)*5*time.Second), rx, rx)
	}
	pts, _, _, _, _ := r.Snapshot()
	if len(pts) > 13 || len(pts) < 11 {
		t.Fatalf("window of 60 s at 5 s should keep about 12 points, got %d", len(pts))
	}
	if pts[0].Gap {
		t.Fatal("series must not start with a gap")
	}
}
