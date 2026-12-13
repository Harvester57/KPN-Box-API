package sysbus

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

func getTime(ctx context.Context, s *Session) error {
	_, err := s.Call(ctx, "Time", "getTime", nil)
	return err
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not met in time")
}

func (b *fakeBox) expire(ctxID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.live, ctxID)
}

func TestKeepAliveReusesOneContext(t *testing.T) {
	box := newFakeBox(t)
	m := NewSessionManager(box.client(t), staticCreds(testPassword), WithKeepAlive(time.Hour))
	for range 5 {
		if err := m.WithSession(context.Background(), getTime); err != nil {
			t.Fatal(err)
		}
	}
	if n := box.loginCount(); n != 1 {
		t.Fatalf("logins = %d, want 1 for 5 batches", n)
	}
	if _, logouts, live := box.snapshot(); len(logouts) != 0 || live != 1 {
		t.Fatalf("context must stay open: logouts %v live %d", logouts, live)
	}
	if st := m.Stats(); !st.Open || st.Logins != 1 {
		t.Fatalf("stats = %+v", st)
	}

	if err := m.Release(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, logouts, live := box.snapshot(); !slices.Equal(logouts, []string{"CTX1"}) || live != 0 {
		t.Fatalf("Release: logouts %v live %d", logouts, live)
	}
	if m.Stats().Open {
		t.Fatal("stats still report an open context")
	}
	// Releasing twice is harmless.
	if err := m.Release(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, logouts, _ := box.snapshot(); len(logouts) != 1 {
		t.Fatalf("second Release logged out again: %v", logouts)
	}
}

func TestUnconfirmedReleaseIsNotCountedAsLogout(t *testing.T) {
	box := newFakeBox(t)
	box.passThroughLogout = true
	m := NewSessionManager(box.client(t), staticCreds(testPassword))
	if err := m.WithSession(context.Background(), getTime); err != nil {
		t.Fatal(err)
	}
	st := m.Stats()
	if st.Logouts != 0 || st.Unreleased != 1 || st.Open {
		t.Fatalf("HTTP 200 with error 196618 must count as unreleased, stats = %+v", st)
	}
	if _, _, live := box.snapshot(); live != 1 {
		t.Fatalf("fake box should still hold the context, live = %d", live)
	}

	box.passThroughLogout = false
	if err := m.WithSession(context.Background(), getTime); err != nil {
		t.Fatal(err)
	}
	if st := m.Stats(); st.Logouts != 1 || st.Unreleased != 1 {
		t.Fatalf("confirmed release, stats = %+v", st)
	}
}

func TestKeepAliveIdleRelease(t *testing.T) {
	box := newFakeBox(t)
	m := NewSessionManager(box.client(t), staticCreds(testPassword), WithKeepAlive(40*time.Millisecond))
	if err := m.WithSession(context.Background(), getTime); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { _, l, _ := box.snapshot(); return len(l) == 1 })
	if _, logouts, live := box.snapshot(); logouts[0] != "CTX1" || live != 0 {
		t.Fatalf("idle release: logouts %v live %d", logouts, live)
	}
	// The next batch opens a fresh context.
	if err := m.WithSession(context.Background(), getTime); err != nil {
		t.Fatal(err)
	}
	if n := box.loginCount(); n != 2 {
		t.Fatalf("logins = %d", n)
	}
}

func TestKeepAliveNotReleasedWhileBatchesKeepComing(t *testing.T) {
	box := newFakeBox(t)
	m := NewSessionManager(box.client(t), staticCreds(testPassword), WithKeepAlive(60*time.Millisecond))
	for range 6 {
		if err := m.WithSession(context.Background(), getTime); err != nil {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if n := box.loginCount(); n != 1 {
		t.Fatalf("logins = %d, want 1 while batches arrive inside the window", n)
	}
	_ = m.Release(context.Background())
}

func TestCloseReleasesKeptContext(t *testing.T) {
	box := newFakeBox(t)
	m := NewSessionManager(box.client(t), staticCreds(testPassword), WithKeepAlive(time.Hour))
	if err := m.WithSession(context.Background(), getTime); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := m.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if _, logouts, live := box.snapshot(); !slices.Equal(logouts, []string{"CTX1"}) || live != 0 {
		t.Fatalf("Close: logouts %v live %d", logouts, live)
	}
	if err := m.WithSession(context.Background(), getTime); !errors.Is(err, ErrClosed) {
		t.Fatalf("after Close err = %v", err)
	}
}

func TestKeepAliveRecoversWhenBoxDropsContext(t *testing.T) {
	box := newFakeBox(t)
	m := NewSessionManager(box.client(t), staticCreds(testPassword), WithKeepAlive(time.Hour))
	if err := m.WithSession(context.Background(), getTime); err != nil {
		t.Fatal(err)
	}
	box.expire("CTX1") // e.g. the box rebooted or its idle timeout passed

	if err := m.WithSession(context.Background(), getTime); err != nil {
		t.Fatalf("expected recovery, got %v", err)
	}
	st := m.Stats()
	if st.Logins != 2 || st.Recoveries != 1 || !st.Open {
		t.Fatalf("stats = %+v", st)
	}
	_, logouts, live := box.snapshot()
	if !slices.Equal(logouts, []string{"CTX1"}) || live != 1 {
		t.Fatalf("logouts %v live %d", logouts, live)
	}
	_ = m.Release(context.Background())
}

func TestKeepAliveDropsContextThatStaysDenied(t *testing.T) {
	box := newFakeBox(t)
	box.denyContexts[1], box.denyContexts[2] = true, true
	m := NewSessionManager(box.client(t), staticCreds(testPassword), WithKeepAlive(time.Hour))
	if err := m.WithSession(context.Background(), getTime); !errors.Is(err, ErrPermission) {
		t.Fatalf("err = %v", err)
	}
	if _, logouts, live := box.snapshot(); len(logouts) != 2 || live != 0 {
		t.Fatalf("a denied context must not be kept: logouts %v live %d", logouts, live)
	}
}

func TestKeepAlivePanicReleasesHeldContext(t *testing.T) {
	box := newFakeBox(t)
	m := NewSessionManager(box.client(t), staticCreds(testPassword), WithKeepAlive(time.Hour))
	if err := m.WithSession(context.Background(), getTime); err != nil {
		t.Fatal(err)
	}
	func() {
		defer func() { _ = recover() }()
		_ = m.WithSession(context.Background(), func(context.Context, *Session) error { panic("boom") })
	}()
	if _, logouts, live := box.snapshot(); !slices.Equal(logouts, []string{"CTX1"}) || live != 0 {
		t.Fatalf("panic: logouts %v live %d", logouts, live)
	}
	if err := m.WithSession(context.Background(), getTime); err != nil {
		t.Fatal(err)
	}
	if n := box.loginCount(); n != 2 {
		t.Fatalf("logins = %d", n)
	}
	_ = m.Release(context.Background())
}
