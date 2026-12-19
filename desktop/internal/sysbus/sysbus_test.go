package sysbus

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func staticCreds(pw string) CredentialsFunc {
	return func(context.Context) (Credentials, error) {
		return Credentials{Username: "admin", Password: pw}, nil
	}
}

func TestParseEnvelopeShapes(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		payload string
		wantErr error
		code    int
	}{
		{"direct object in status", `{"status":{"Total":1,"Free":2}}`, `{"Total":1,"Free":2}`, nil, 0},
		{"direct scalar in status", `{"status":"Medium"}`, `"Medium"`, nil, 0},
		{"direct list in status", `{"status":["02:00:00:00:02:00"]}`, `["02:00:00:00:02:00"]`, nil, 0},
		{"bool status plus data", `{"status":true,"data":{"LinkState":"up"}}`, `{"LinkState":"up"}`, nil, 0},
		{"int status plus data", `{"status":0,"data":{"contextID":"x"}}`, `{"contextID":"x"}`, nil, 0},
		{"null status plus data", `{"status":null,"data":{"time":"t"}}`, `{"time":"t"}`, nil, 0},
		{"error envelope", `{"status":null,"errors":[{"error":13,"description":"Permission denied","info":"NMC.Wifi"}]}`, "", ErrPermission, 13},
		{"top-level error", `{"error":196618,"description":"Object or parameter not found","info":"ws"}`, "", ErrNotFound, 196618},
		{"invalid value", `{"status":null,"errors":[{"error":196609,"description":"Invalid parameter value","info":"x"}]}`, "", ErrInvalidValue, 196609},
		{"execution failed", `{"status":null,"errors":[{"error":196630,"description":"Function execution failed","info":"x"}]}`, "", ErrExecFailed, 196630},
		{"sah-ws-1 wrapper", `{"result":{"status":true,"data":{"time":"t"}}}`, `{"time":"t"}`, nil, 0},
		{"garbage", `<html>`, "", ErrParse, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := parseEnvelope("Svc", "m", []byte(tc.body))
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				var rpc *RPCError
				if tc.code != 0 && (!errors.As(err, &rpc) || rpc.Code != tc.code) {
					t.Fatalf("err = %#v, want RPCError code %d", err, tc.code)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := string(res.Payload()); got != tc.payload {
				t.Fatalf("payload = %s, want %s", got, tc.payload)
			}
		})
	}
}

func TestResultBool(t *testing.T) {
	res, _ := parseEnvelope("S", "set", []byte(`{"status":true}`))
	if !res.Bool() {
		t.Fatal("want true")
	}
	res, _ = parseEnvelope("S", "set", []byte(`{"status":null}`))
	if res.Bool() {
		t.Fatal("want false for null status")
	}
}

func TestCallUnauthenticated(t *testing.T) {
	box := newFakeBox(t)
	c := box.client(t)

	res, err := c.Call(context.Background(), "NMC", "getWANStatus", nil)
	if err != nil {
		t.Fatal(err)
	}
	var wan struct{ IPAddress string }
	if err := res.Decode(&wan); err != nil || wan.IPAddress != "203.0.113.7" {
		t.Fatalf("decode = %+v, %v", wan, err)
	}

	reqs, _, _ := box.snapshot()
	r := reqs[0]
	if r.ContentType != ContentTypeCall {
		t.Errorf("Content-Type = %q", r.ContentType)
	}
	if r.Authorization != "" || r.Cookie != "" || r.XContext != "" {
		t.Errorf("unauthenticated call leaked auth headers: %+v", r)
	}
	if string(r.Parameters) != "{}" {
		t.Errorf("nil params must encode as {}, got %s", r.Parameters)
	}

	if _, err := c.Call(context.Background(), "NMC.Wifi", "get", nil); !errors.Is(err, ErrPermission) {
		t.Fatalf("anonymous NMC.Wifi:get err = %v, want ErrPermission", err)
	}
}

func TestWithSessionProtocol(t *testing.T) {
	box := newFakeBox(t)
	var activity []bool
	m := NewSessionManager(box.client(t), staticCreds(testPassword),
		WithActivityHook(func(a bool) { activity = append(activity, a) }))

	err := m.WithSession(context.Background(), func(ctx context.Context, s *Session) error {
		res, err := s.Call(ctx, "DeviceInfo.MemoryStatus", "get", nil)
		if err != nil {
			return err
		}
		var mem struct{ Total int }
		return res.Decode(&mem)
	})
	if err != nil {
		t.Fatal(err)
	}

	reqs, logouts, live := box.snapshot()
	if len(reqs) != 3 {
		t.Fatalf("want login, call, logout; got %d requests", len(reqs))
	}
	login, call, logout := reqs[0], reqs[1], reqs[2]

	if login.Authorization != "X-Sah-Login" || login.ContentType != ContentTypeLogin {
		t.Errorf("login headers = %q / %q", login.Authorization, login.ContentType)
	}
	if login.Service != "sah.Device.Information" || login.Method != "createContext" {
		t.Errorf("login target = %s:%s", login.Service, login.Method)
	}
	var lp map[string]string
	_ = json.Unmarshal(login.Parameters, &lp)
	if lp["applicationName"] != "webui" || lp["username"] != "admin" || lp["password"] != testPassword {
		t.Errorf("login params = %v", lp)
	}

	if call.Authorization != "X-Sah CTX1" || call.XContext != "CTX1" {
		t.Errorf("call auth = %q / %q", call.Authorization, call.XContext)
	}
	if call.Cookie != testCookie {
		t.Errorf("cookie with '/' in its name must pass through verbatim: got %q want %q", call.Cookie, testCookie)
	}

	if logout.Authorization != "X-Sah-Logout CTX1" || logout.Method != "releaseContext" {
		t.Errorf("logout = %q %s", logout.Authorization, logout.Method)
	}
	if logout.Cookie != testCookie || logout.XContext != "CTX1" {
		t.Errorf("logout must carry the session cookie and X-Context: %+v", logout)
	}
	if !slices.Equal(logouts, []string{"CTX1"}) || live != 0 {
		t.Errorf("logouts = %v, live contexts = %d", logouts, live)
	}
	if !slices.Equal(activity, []bool{true, false}) {
		t.Errorf("activity = %v", activity)
	}
}

func TestWithSessionReleasesOnEveryPath(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name string
		run  func(m *SessionManager) error
	}{
		{"callback error", func(m *SessionManager) error {
			return m.WithSession(context.Background(), func(context.Context, *Session) error { return boom })
		}},
		{"callback panic", func(m *SessionManager) (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = boom
				}
			}()
			return m.WithSession(context.Background(), func(context.Context, *Session) error { panic("kaboom") })
		}},
		{"caller context cancelled mid-session", func(m *SessionManager) error {
			ctx, cancel := context.WithCancel(context.Background())
			return m.WithSession(ctx, func(context.Context, *Session) error {
				cancel()
				return boom
			})
		}},
		{"rpc error inside session", func(m *SessionManager) error {
			return m.WithSession(context.Background(), func(ctx context.Context, s *Session) error {
				_, err := s.Call(ctx, "Does.Not", "exist", nil)
				if !errors.Is(err, ErrNotFound) {
					t.Errorf("err = %v, want ErrNotFound", err)
				}
				return boom
			})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			box := newFakeBox(t)
			m := NewSessionManager(box.client(t), staticCreds(testPassword))
			if err := tc.run(m); !errors.Is(err, boom) {
				t.Fatalf("err = %v, want boom", err)
			}
			_, logouts, live := box.snapshot()
			if !slices.Equal(logouts, []string{"CTX1"}) || live != 0 {
				t.Fatalf("want exactly one X-Sah-Logout CTX1, got %v (live %d)", logouts, live)
			}
			// The manager must still be usable afterwards (semaphore released).
			if err := m.WithSession(context.Background(), func(context.Context, *Session) error { return nil }); err != nil {
				t.Fatalf("manager unusable after %s: %v", tc.name, err)
			}
		})
	}
}

func TestWithSessionRetriesOnceOnPermissionDenied(t *testing.T) {
	t.Run("recovers with a fresh context", func(t *testing.T) {
		box := newFakeBox(t)
		box.denyContexts[1] = true
		m := NewSessionManager(box.client(t), staticCreds(testPassword))
		runs := 0
		err := m.WithSession(context.Background(), func(ctx context.Context, s *Session) error {
			runs++
			_, err := s.Call(ctx, "Time", "getTime", nil)
			return err
		})
		if err != nil || runs != 2 {
			t.Fatalf("err = %v, runs = %d", err, runs)
		}
		_, logouts, live := box.snapshot()
		if !slices.Equal(logouts, []string{"CTX1", "CTX2"}) || live != 0 {
			t.Fatalf("logouts = %v live = %d", logouts, live)
		}
	})
	t.Run("gives up after the second attempt", func(t *testing.T) {
		box := newFakeBox(t)
		box.denyContexts[1], box.denyContexts[2] = true, true
		m := NewSessionManager(box.client(t), staticCreds(testPassword))
		err := m.WithSession(context.Background(), func(ctx context.Context, s *Session) error {
			_, err := s.Call(ctx, "Time", "getTime", nil)
			return err
		})
		if !errors.Is(err, ErrPermission) {
			t.Fatalf("err = %v, want ErrPermission", err)
		}
		if n := box.loginCount(); n != 2 {
			t.Fatalf("logins = %d, want 2", n)
		}
		_, logouts, _ := box.snapshot()
		if len(logouts) != 2 {
			t.Fatalf("logouts = %v, want 2", logouts)
		}
	})
}

func TestRejectedPasswordIsNeverRetried(t *testing.T) {
	box := newFakeBox(t)
	m := NewSessionManager(box.client(t), staticCreds("wrong"))
	called := false
	fn := func(context.Context, *Session) error { called = true; return nil }

	if err := m.WithSession(context.Background(), fn); !errors.Is(err, ErrAuth) {
		t.Fatalf("err = %v, want ErrAuth", err)
	}
	if !m.Blocked() {
		t.Fatal("manager must block after a 401")
	}
	for range 3 {
		if err := m.WithSession(context.Background(), fn); !errors.Is(err, ErrAuthRequired) {
			t.Fatalf("err = %v, want ErrAuthRequired", err)
		}
	}
	if n := box.loginCount(); n != 1 {
		t.Fatalf("a rejected password was retried: %d login attempts", n)
	}
	if called {
		t.Fatal("callback ran without a session")
	}
	if strings.Contains(m.WithSession(context.Background(), fn).Error(), "wrong") {
		t.Fatal("error message leaks the password")
	}

	m.ResetAuth()
	if err := m.WithSession(context.Background(), fn); !errors.Is(err, ErrAuth) {
		t.Fatalf("after ResetAuth err = %v, want a fresh ErrAuth", err)
	}
	if n := box.loginCount(); n != 2 {
		t.Fatalf("logins after reset = %d, want 2", n)
	}
}

func TestMissingPasswordMakesNoRequest(t *testing.T) {
	box := newFakeBox(t)
	m := NewSessionManager(box.client(t), staticCreds(""))
	err := m.WithSession(context.Background(), func(context.Context, *Session) error { return nil })
	if !errors.Is(err, ErrAuthRequired) {
		t.Fatalf("err = %v", err)
	}
	if reqs, _, _ := box.snapshot(); len(reqs) != 0 {
		t.Fatalf("made %d requests without a password", len(reqs))
	}
}

func TestCallExtenderEnvelope(t *testing.T) {
	box := newFakeBox(t)
	box.authReply["Devices.Device.02:00:00:00:04:15.SSW:execAPI"] = `{"status":{"Total":123256,"Free":38124}}`
	m := NewSessionManager(box.client(t), staticCreds(testPassword))
	err := m.WithSession(context.Background(), func(ctx context.Context, s *Session) error {
		res, err := s.CallExtender(ctx, "02:00:00:00:04:15", "DeviceInfo.MemoryStatus", "get", nil)
		if err != nil {
			return err
		}
		var mem struct{ Total int }
		if err := res.Decode(&mem); err != nil || mem.Total != 123256 {
			t.Errorf("mem = %+v, %v", mem, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	reqs, _, _ := box.snapshot()
	var inner map[string]any
	_ = json.Unmarshal(reqs[1].Parameters, &inner)
	if inner["service"] != "DeviceInfo.MemoryStatus" || inner["method"] != "get" {
		t.Fatalf("execAPI parameters = %v", inner)
	}
}

func TestIntrospect(t *testing.T) {
	box := newFakeBox(t)
	c := box.client(t)
	raw, err := c.Introspect(context.Background(), "Time")
	if err != nil || !strings.Contains(string(raw), "objectInfo") {
		t.Fatalf("Introspect(Time) = %s, %v", raw, err)
	}
	if _, err := c.Introspect(context.Background(), "DeviceInfo"); !errors.Is(err, ErrPermission) {
		t.Fatalf("streamed error fragment: err = %v, want ErrPermission", err)
	}
}

func TestTransportErrors(t *testing.T) {
	t.Run("unreachable", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		url := srv.URL
		srv.Close()
		c, _ := NewClient(url)
		if _, err := c.Call(context.Background(), "NMC", "getWANStatus", nil); !errors.Is(err, ErrConnection) {
			t.Fatalf("err = %v, want ErrConnection", err)
		}
	})
	t.Run("timeout", func(t *testing.T) {
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-release }))
		defer srv.Close()
		defer close(release)
		c, _ := NewClient(srv.URL)
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		if _, err := c.Call(ctx, "NMC", "getWANStatus", nil); !errors.Is(err, ErrTimeout) {
			t.Fatalf("err = %v, want ErrTimeout", err)
		}
	})
	t.Run("http 500", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()
		c, _ := NewClient(srv.URL)
		var he *HTTPError
		if _, err := c.Call(context.Background(), "NMC", "getWANStatus", nil); !errors.As(err, &he) || he.StatusCode != 500 {
			t.Fatalf("err = %v, want HTTPError 500", err)
		}
	})
}

func TestCloseWaitsForInFlightSession(t *testing.T) {
	box := newFakeBox(t)
	m := NewSessionManager(box.client(t), staticCreds(testPassword))
	inside := make(chan struct{})
	finish := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- m.WithSession(context.Background(), func(context.Context, *Session) error {
			close(inside)
			<-finish
			return nil
		})
	}()
	<-inside

	closed := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		closed <- m.Close(ctx)
	}()
	select {
	case <-closed:
		t.Fatal("Close returned while a session was still open")
	case <-time.After(50 * time.Millisecond):
	}
	close(finish)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := <-closed; err != nil {
		t.Fatal(err)
	}
	if _, logouts, live := box.snapshot(); len(logouts) != 1 || live != 0 {
		t.Fatalf("logouts = %v live = %d", logouts, live)
	}
	if err := m.WithSession(context.Background(), func(context.Context, *Session) error { return nil }); !errors.Is(err, ErrClosed) {
		t.Fatalf("after Close err = %v, want ErrClosed", err)
	}
}

func TestNewClientNormalizesHost(t *testing.T) {
	for in, want := range map[string]string{
		"192.168.2.254":         "http://192.168.2.254",
		"http://192.168.2.254/": "http://192.168.2.254",
		"":                      DefaultHost,
		"https://box.lan/ws":    "https://box.lan",
	} {
		c, err := NewClient(in)
		if err != nil || c.BaseURL() != want {
			t.Errorf("NewClient(%q) = %q, %v; want %q", in, c.BaseURL(), err, want)
		}
	}
}
