package poller

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoopPollsImmediatelyAndOnTrigger(t *testing.T) {
	var n atomic.Int32
	got := make(chan int32, 10)
	l := NewLoop(time.Hour, time.Second,
		func(context.Context) int32 { return n.Add(1) },
		func(v int32) { got <- v })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go l.Run(ctx)

	if v := <-got; v != 1 {
		t.Fatalf("first emit = %d", v)
	}
	l.Trigger()
	select {
	case v := <-got:
		if v != 2 {
			t.Fatalf("triggered emit = %d", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Trigger did not cause a fetch")
	}
	if v, ok := l.Latest(); !ok || v != 2 {
		t.Fatalf("Latest = %d, %v", v, ok)
	}
}

func TestLoopStopsOnCancel(t *testing.T) {
	l := NewLoop(time.Millisecond, time.Second, func(context.Context) int { return 1 }, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { l.Run(ctx); close(done) }()
	time.Sleep(10 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return after cancel")
	}
}
