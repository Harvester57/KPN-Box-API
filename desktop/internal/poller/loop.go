// Package poller runs periodic fetches and publishes their results.
package poller

import (
	"context"
	"sync"
	"time"
)

// Loop calls fetch every interval (and on demand through Trigger), keeps the
// latest value and hands each one to emit. One fetch runs at a time.
type Loop[T any] struct {
	interval time.Duration
	timeout  time.Duration
	fetch    func(ctx context.Context) T
	emit     func(T)
	trigger  chan struct{}

	mu     sync.RWMutex
	latest T
	has    bool
}

// NewLoop builds a loop. timeout bounds each fetch.
func NewLoop[T any](interval, timeout time.Duration, fetch func(ctx context.Context) T, emit func(T)) *Loop[T] {
	return &Loop[T]{
		interval: interval,
		timeout:  timeout,
		fetch:    fetch,
		emit:     emit,
		trigger:  make(chan struct{}, 1),
	}
}

// Run polls immediately and then on every tick until ctx is cancelled.
func (l *Loop[T]) Run(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		case <-l.trigger:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		}
		l.once(ctx)
		if ctx.Err() != nil {
			return
		}
		timer.Reset(l.interval)
	}
}

func (l *Loop[T]) once(ctx context.Context) {
	fctx, cancel := context.WithTimeout(ctx, l.timeout)
	v := l.fetch(fctx)
	cancel()
	if ctx.Err() != nil {
		return
	}
	l.mu.Lock()
	l.latest, l.has = v, true
	l.mu.Unlock()
	if l.emit != nil {
		l.emit(v)
	}
}

// Trigger requests an immediate fetch; extra requests while one is pending coalesce.
func (l *Loop[T]) Trigger() {
	select {
	case l.trigger <- struct{}{}:
	default:
	}
}

// Latest returns the most recent value, if any.
func (l *Loop[T]) Latest() (T, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.latest, l.has
}
