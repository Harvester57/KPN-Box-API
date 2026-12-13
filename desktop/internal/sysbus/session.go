package sysbus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	loginService = "sah.Device.Information"
	// DefaultApplicationName is the applicationName the WebUI uses.
	DefaultApplicationName = "webui"
	// DefaultUsername is the only admin account on the KPN Box 12.
	DefaultUsername = "admin"

	defaultLogoutTimeout = 3 * time.Second
)

// Credentials authenticate a session. The password never leaves the Go side.
type Credentials struct {
	Username string
	Password string
}

// CredentialsFunc supplies credentials at login time, so the password can stay
// in the OS keyring between sessions. Return ErrAuthRequired when none exist.
type CredentialsFunc func(ctx context.Context) (Credentials, error)

type authState struct {
	contextID string
	cookie    string
}

// apply sets the three headers every authenticated request needs.
func (a *authState) apply(h http.Header) {
	h.Set("Authorization", "X-Sah "+a.contextID)
	h.Set("X-Context", a.contextID)
	if a.cookie != "" {
		h.Set("Cookie", a.cookie)
	}
}

// Session is an authenticated context. It is valid only inside the callback
// passed to SessionManager.WithSession and must not be retained.
type Session struct {
	client *Client
	auth   authState
}

// Call invokes service:method inside the authenticated context.
func (s *Session) Call(ctx context.Context, service, method string, params any) (Result, error) {
	return s.client.call(ctx, service, method, params, &s.auth)
}

// Introspect performs an authenticated GET /ws/<objectPath>.
func (s *Session) Introspect(ctx context.Context, objectPath string) (json.RawMessage, error) {
	return s.client.introspect(ctx, objectPath, &s.auth)
}

// CallExtender proxies service:method to a paired SuperWifi extender through
// Devices.Device.<mac>.SSW:execAPI (docs/05). The extender's own envelope is
// returned inline and normalized like any other answer.
func (s *Session) CallExtender(ctx context.Context, mac, service, method string, params any) (Result, error) {
	if params == nil {
		params = struct{}{}
	}
	return s.Call(ctx, "Devices.Device."+mac+".SSW", "execAPI", map[string]any{
		"service":    service,
		"method":     method,
		"parameters": params,
	})
}

// SessionStats counts session activity since the manager was created.
type SessionStats struct {
	Logins     int64 `json:"logins"`
	Logouts    int64 `json:"logouts"`    // releases the box confirmed
	Unreleased int64 `json:"unreleased"` // releases that failed or were not confirmed; the box times those out
	Recoveries int64 `json:"recoveries"` // re-logins after PCB error 13
	Open       bool  `json:"open"`       // a context is currently held
}

// SessionManager hands out authenticated sessions, one batch at a time.
//
// With no keep-alive (the default) every batch logs in and out. With a
// keep-alive window the context is reused by batches that arrive within the
// window and released once it passes idle, on Release, and on Close. Each
// login increments persistent counters on the box (UserManagement.LoginCounters),
// so the desktop app keeps a context alive while it polls instead of logging in
// every few seconds.
//
// Every context it opens is released with "Authorization: X-Sah-Logout <ctx>"
// (AGENTS.md rule 3) on every exit path, including panics and cancellation of
// the caller's context. Rejected credentials block further logins until
// ResetAuth is called, because each failed attempt increments the box's
// LoginFailureCounter.
type SessionManager struct {
	client        *Client
	creds         CredentialsFunc
	appName       string
	logoutTimeout time.Duration
	keepAlive     time.Duration
	onActive      func(active bool)
	log           *slog.Logger

	sem     chan struct{}
	blocked atomic.Bool
	closed  atomic.Bool

	// Guarded by sem.
	held *Session

	timerMu sync.Mutex
	timer   *time.Timer
	gen     uint64

	logins, logouts, unreleased, recoveries atomic.Int64
	open                                    atomic.Bool
}

// ManagerOption configures a SessionManager.
type ManagerOption func(*SessionManager)

// WithApplicationName overrides the createContext applicationName.
func WithApplicationName(name string) ManagerOption {
	return func(m *SessionManager) { m.appName = name }
}

// WithActivityHook is called with true when a context opens and false when it
// has been released; the UI uses it for its session indicator.
func WithActivityHook(fn func(active bool)) ManagerOption {
	return func(m *SessionManager) { m.onActive = fn }
}

// WithLogger sets the logger used for best-effort logout failures.
func WithLogger(l *slog.Logger) ManagerOption {
	return func(m *SessionManager) { m.log = l }
}

// WithKeepAlive keeps a context open for d after the last batch, so batches
// arriving within d reuse it. Zero (the default) releases after every batch.
func WithKeepAlive(d time.Duration) ManagerOption {
	return func(m *SessionManager) { m.keepAlive = d }
}

// NewSessionManager returns a manager for client that obtains credentials from creds.
func NewSessionManager(client *Client, creds CredentialsFunc, opts ...ManagerOption) *SessionManager {
	m := &SessionManager{
		client:        client,
		creds:         creds,
		appName:       DefaultApplicationName,
		logoutTimeout: defaultLogoutTimeout,
		log:           slog.Default(),
		sem:           make(chan struct{}, 1),
	}
	for _, o := range opts {
		o(m)
	}
	return m
}

// Blocked reports whether logins are suspended after rejected credentials.
func (m *SessionManager) Blocked() bool { return m.blocked.Load() }

// ResetAuth lifts the block after the user supplied new credentials.
func (m *SessionManager) ResetAuth() { m.blocked.Store(false) }

// Stats reports login, logout and recovery counts.
func (m *SessionManager) Stats() SessionStats {
	return SessionStats{
		Logins:     m.logins.Load(),
		Logouts:    m.logouts.Load(),
		Unreleased: m.unreleased.Load(),
		Recoveries: m.recoveries.Load(),
		Open:       m.open.Load(),
	}
}

// WithSession runs fn inside an authenticated context.
//
// If fn fails with ErrPermission (PCB error 13) the context is treated as
// dead: it is released, a new one is opened, and fn runs a second time. fn
// must therefore be safe to repeat (reads, or writes that set an absolute
// value), and should return ErrPermission only when the session itself is
// unusable, not when one optional object is denied.
func (m *SessionManager) WithSession(ctx context.Context, fn func(ctx context.Context, s *Session) error) error {
	if m.closed.Load() {
		return ErrClosed
	}
	if m.blocked.Load() {
		return ErrAuthRequired
	}
	if err := m.acquire(ctx); err != nil {
		return err
	}
	defer m.release()
	if m.closed.Load() {
		return ErrClosed
	}
	m.stopTimer()

	s := m.held
	m.held = nil
	if s == nil {
		var err error
		if s, err = m.login(ctx); err != nil {
			return err
		}
	}

	err := m.run(ctx, s, fn)
	if errors.Is(err, ErrPermission) && ctx.Err() == nil {
		m.logout(ctx, s)
		m.recoveries.Add(1)
		if s, err = m.login(ctx); err != nil {
			return err
		}
		err = m.run(ctx, s, fn)
	}

	if errors.Is(err, ErrPermission) || m.keepAlive <= 0 || m.closed.Load() {
		m.logout(ctx, s)
	} else {
		m.park(s)
	}
	return err
}

// run calls fn and releases the context if fn panics, then re-panics.
func (m *SessionManager) run(ctx context.Context, s *Session, fn func(ctx context.Context, s *Session) error) error {
	defer func() {
		if r := recover(); r != nil {
			m.logout(ctx, s)
			panic(r)
		}
	}()
	return fn(ctx, s)
}

// Release logs out a context kept alive for reuse, if any. The app calls it
// when its window is hidden or the user signs out.
func (m *SessionManager) Release(ctx context.Context) error {
	if err := m.acquire(ctx); err != nil {
		return err
	}
	defer m.release()
	m.stopTimer()
	if s := m.held; s != nil {
		m.held = nil
		m.logout(ctx, s)
	}
	return nil
}

// Close stops new sessions, waits (up to ctx's deadline) for an in-flight
// batch to finish, and releases any context kept alive.
func (m *SessionManager) Close(ctx context.Context) error {
	m.closed.Store(true)
	return m.Release(ctx)
}

func (m *SessionManager) acquire(ctx context.Context) error {
	select {
	case m.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (m *SessionManager) release() { <-m.sem }

// park keeps s for reuse and arms the idle timer. Caller holds sem.
func (m *SessionManager) park(s *Session) {
	m.held = s
	m.timerMu.Lock()
	defer m.timerMu.Unlock()
	m.gen++
	gen := m.gen
	m.timer = time.AfterFunc(m.keepAlive, func() { m.idleRelease(gen) })
}

func (m *SessionManager) stopTimer() {
	m.timerMu.Lock()
	defer m.timerMu.Unlock()
	m.gen++
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
}

// idleRelease logs out the parked context when its keep-alive expires. If a
// batch is running it does nothing: that batch re-parks and re-arms the timer.
func (m *SessionManager) idleRelease(gen uint64) {
	select {
	case m.sem <- struct{}{}:
	default:
		return
	}
	defer m.release()
	m.timerMu.Lock()
	current := gen == m.gen
	m.timerMu.Unlock()
	if !current || m.held == nil {
		return
	}
	s := m.held
	m.held = nil
	m.logout(context.Background(), s)
}

type loginResponse struct {
	Status json.RawMessage `json:"status"`
	Data   struct {
		ContextID string `json:"contextID"`
		Username  string `json:"username"`
		Groups    string `json:"groups"`
	} `json:"data"`
}

func (m *SessionManager) login(ctx context.Context) (*Session, error) {
	cr, err := m.creds(ctx)
	if err != nil {
		return nil, err
	}
	if cr.Password == "" {
		return nil, ErrAuthRequired
	}
	if cr.Username == "" {
		cr.Username = DefaultUsername
	}

	h := http.Header{}
	h.Set("Content-Type", ContentTypeLogin)
	h.Set("Authorization", "X-Sah-Login")
	params := map[string]string{
		"applicationName": m.appName,
		"username":        cr.Username,
		"password":        cr.Password,
	}
	status, hdr, body, err := m.client.post(ctx, loginService, "createContext", params, h)
	if err != nil {
		return nil, err
	}
	if status == http.StatusUnauthorized {
		m.blocked.Store(true)
		return nil, fmt.Errorf("%w: createContext returned HTTP 401", ErrAuth)
	}
	if status != http.StatusOK {
		return nil, &HTTPError{Service: loginService, Method: "createContext", StatusCode: status}
	}
	var lr loginResponse
	if err := json.Unmarshal(body, &lr); err != nil {
		return nil, fmt.Errorf("%w: createContext: %v", ErrParse, err)
	}
	if lr.Data.ContextID == "" {
		if strings.TrimSpace(string(lr.Status)) == "1" {
			m.blocked.Store(true)
			return nil, fmt.Errorf("%w: createContext returned status 1", ErrAuth)
		}
		return nil, fmt.Errorf("%w: createContext returned no contextID", ErrParse)
	}
	m.logins.Add(1)
	m.open.Store(true)
	m.setActive(true)
	return &Session{
		client: m.client,
		auth:   authState{contextID: lr.Data.ContextID, cookie: sessionCookie(hdr)},
	}, nil
}

// logout releases the context. It runs even if ctx is already cancelled.
func (m *SessionManager) logout(ctx context.Context, s *Session) {
	lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), m.logoutTimeout)
	defer cancel()
	h := http.Header{}
	h.Set("Content-Type", ContentTypeCall)
	s.auth.apply(h)
	// mod_sah_ws only intercepts releaseContext with this exact header; with
	// "X-Sah <ctx>" the call falls through to PCB and the context stays open.
	h.Set("Authorization", "X-Sah-Logout "+s.auth.contextID)
	status, _, body, err := m.client.post(lctx, loginService, "releaseContext",
		map[string]string{"applicationName": m.appName}, h)
	if err == nil && status != http.StatusOK {
		err = &HTTPError{Service: loginService, Method: "releaseContext", StatusCode: status}
	}
	if err == nil {
		// A release that fell through to the PCB bus still answers HTTP 200,
		// with error 196618 in the body; only an error-free body ({"status":0})
		// means mod_sah_ws closed the context.
		_, err = parseEnvelope(loginService, "releaseContext", body)
	}
	if err != nil {
		m.unreleased.Add(1)
		m.log.Warn("sysbus: releaseContext not confirmed; the box will expire the context on its own",
			"status", status, "err", err)
	} else {
		m.logouts.Add(1)
	}
	// Either way this manager no longer holds the context.
	m.open.Store(false)
	m.setActive(false)
}

func (m *SessionManager) setActive(active bool) {
	if m.onActive != nil {
		m.onActive(active)
	}
}

// sessionCookie extracts "<etag>/sessid=<token>" verbatim from Set-Cookie.
// The cookie name contains '/', which net/http's cookie parser rejects, so the
// raw header is used instead of a cookie jar.
func sessionCookie(h http.Header) string {
	var first string
	for _, v := range h.Values("Set-Cookie") {
		pair := strings.TrimSpace(strings.SplitN(v, ";", 2)[0])
		if pair == "" {
			continue
		}
		if strings.Contains(pair, "sessid=") {
			return pair
		}
		if first == "" {
			first = pair
		}
	}
	return first
}
