package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/poller"
	"kpnbox-desktop/internal/secrets"
	"kpnbox-desktop/internal/settings"
	"kpnbox-desktop/internal/sysbus"
)

const (
	appVersion = "0.3.0"
	// applicationName is sent in createContext and releaseContext.
	applicationName = "KPNBoxDesktop"

	tier1Interval = 10 * time.Second
	tier1Timeout  = 8 * time.Second

	liveInterval      = 5 * time.Second
	inventoryInterval = 30 * time.Second
	pageInterval      = 30 * time.Second // Wi-Fi and Security pages, only while open
	tier2Timeout      = 20 * time.Second
	// A context is kept open for reuse while the app polls, and released after
	// this much inactivity (and immediately when the window is hidden).
	sessionKeepAlive = 45 * time.Second

	throughputWindow = 10 * time.Minute
	throughputMaxGap = 3 * liveInterval

	maxBackoff = 5 * time.Minute

	EventTier1     = "tier1:update"
	EventAuth      = "auth:update"
	EventLive      = "live:update"
	EventInventory = "inventory:update"
	EventWifi      = "wifi:update"
	EventSecurity  = "security:update"
)

// Auth states reported to the UI.
const (
	AuthSignedOut = "signedOut"
	AuthChecking  = "checking"
	AuthSignedIn  = "signedIn"
	AuthRejected  = "rejected"
)

// App is bound to the frontend: its exported methods become JS calls.
type App struct {
	ctx      context.Context
	cancel   context.CancelFunc
	host     string
	client   *sysbus.Client
	sessions *sysbus.SessionManager
	store    *secrets.Keyring
	state    *settings.File // nil if the config directory is unavailable
	log      *slog.Logger
	closing  atomic.Bool

	tier1 *poller.Loop[Tier1View]
	rates *poller.RateTracker
	kick  chan struct{}

	mu            sync.Mutex
	password      string
	remembered    bool
	authState     string
	authMessage   string
	visible       bool
	invRequested  bool
	route         string // page the UI shows
	pageRequested bool   // fetch the current page's batch at the next tick
	latestLive    *LiveView
	latestInv     *InventoryView
	latestWifi    *WifiView
	latestSec     *SecurityView
	lastWifi      *kpnbox.WifiData
	lastSec       *kpnbox.SecurityData
	lastInventory kpnbox.Inventory
	hasInventory  bool
}

// NewApp builds the app for the box at host.
func NewApp(host string) (*App, error) {
	client, err := sysbus.NewClient(host)
	if err != nil {
		return nil, err
	}
	a := &App{
		host:      client.BaseURL(),
		client:    client,
		store:     secrets.NewKeyring(sysbus.DefaultUsername, client.BaseURL()),
		log:       newLogger(),
		rates:     poller.NewRateTracker(throughputWindow, throughputMaxGap),
		kick:      make(chan struct{}, 1),
		authState: AuthSignedOut,
		visible:   true,
	}
	a.sessions = sysbus.NewSessionManager(client, a.credentials,
		// Its own name, not the WebUI's "webui": the box then does not count the
		// app's logins in AdminWebuiSuccessCounter (measured live).
		sysbus.WithApplicationName(applicationName),
		sysbus.WithKeepAlive(sessionKeepAlive),
		sysbus.WithLogger(a.log),
		sysbus.WithActivityHook(a.onSessionActivity),
	)
	if f, err := settings.Default(); err == nil {
		a.state = f
	} else {
		a.log.Warn("no config directory; a rejected saved password will be retried once per start", "err", err)
	}
	return a, nil
}

// emit sends an event to the frontend unless the app is shutting down.
func (a *App) emit(name string, payload any) {
	if a.ctx == nil || a.closing.Load() {
		return
	}
	runtime.EventsEmit(a.ctx, name, payload)
}

// markRejected records (or clears, with ok) that the box rejected the saved
// password, so the next start does not send it again.
func (a *App) markRejected(rejected bool) {
	if a.state == nil {
		return
	}
	account := ""
	if rejected {
		account = a.store.Account()
	}
	if err := a.state.Update(func(s *settings.State) { s.RejectedAccount = account }); err != nil {
		a.log.Warn("could not save auth state", "err", err)
	}
}

func (a *App) savedPasswordRejected() bool {
	if a.state == nil {
		return false
	}
	s, err := a.state.Load()
	return err == nil && s.RejectedAccount == a.store.Account()
}

// newLogger writes to the file named by KPNBOX_LOG, or discards. It never
// receives passwords: only states, counts and error codes are logged.
func newLogger() *slog.Logger {
	w := io.Discard
	if p := os.Getenv("KPNBOX_LOG"); p != "" {
		//nolint:gosec // G703: KPNBOX_LOG is an explicit user-configured log file path.
		if f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
			w = f
		}
	}
	return slog.New(slog.NewTextHandler(w, nil))
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	pollCtx, cancel := context.WithCancel(ctx)
	a.cancel = cancel

	if pw, err := a.store.Get(); err == nil && pw != "" {
		a.mu.Lock()
		a.remembered = true
		if a.savedPasswordRejected() {
			a.authState = AuthRejected
			a.authMessage = "The box rejected the saved password last time. Sign in again."
			a.log.Info("saved password was rejected before; not sending it", "account", a.store.Account())
		} else {
			a.password, a.authState = pw, AuthSignedIn
			a.log.Info("using stored credentials", "account", a.store.Account())
		}
		a.mu.Unlock()
	} else if err != nil && !errors.Is(err, secrets.ErrNotFound) {
		a.log.Warn("credential store unavailable", "err", err)
	}

	a.tier1 = poller.NewLoop(tier1Interval, tier1Timeout,
		func(ctx context.Context) Tier1View {
			return newTier1View(a.host, kpnbox.FetchTier1(ctx, a.client))
		},
		func(v Tier1View) { a.emit(EventTier1, v) },
	)
	go a.tier1.Run(pollCtx)
	go a.runTier2(pollCtx)
}

func (a *App) shutdown(context.Context) {
	a.closing.Store(true)
	if a.cancel != nil {
		a.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := a.sessions.Close(ctx); err != nil {
		a.log.Warn("session close on shutdown", "err", err)
	}
	st := a.sessions.Stats()
	a.log.Info("shutdown", "logins", st.Logins, "logouts", st.Logouts, "unreleased", st.Unreleased,
		"recoveries", st.Recoveries, "open", st.Open)
}

func (a *App) credentials(context.Context) (sysbus.Credentials, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.password == "" {
		return sysbus.Credentials{}, sysbus.ErrAuthRequired
	}
	return sysbus.Credentials{Username: sysbus.DefaultUsername, Password: a.password}, nil
}

func (a *App) onSessionActivity(open bool) {
	st := a.sessions.Stats()
	a.log.Info("session", "open", open, "logins", st.Logins, "logouts", st.Logouts, "unreleased", st.Unreleased)
	a.emit(EventAuth, a.authView())
}

// ---- bound methods ----

// AppInfo is static information for the UI chrome.
type AppInfo struct {
	Version string `json:"version"`
	Host    string `json:"host"`
}

// GetAppInfo returns the app version and the box address.
func (a *App) GetAppInfo() AppInfo {
	return AppInfo{Version: appVersion, Host: a.host}
}

// GetTier1 returns the latest anonymous snapshot, or nil before the first poll finishes.
func (a *App) GetTier1() *Tier1View {
	if a.tier1 == nil {
		return nil
	}
	if v, ok := a.tier1.Latest(); ok {
		return &v
	}
	return nil
}

// RefreshTier1 asks for an immediate anonymous poll; the result arrives as an event.
func (a *App) RefreshTier1() {
	if a.tier1 != nil {
		a.tier1.Trigger()
	}
	a.kickTier2(false)
}

// AuthView describes the sign-in state. It never contains the password.
type AuthView struct {
	State       string `json:"state"`
	Message     string `json:"message"`
	Remembered  bool   `json:"remembered"`
	Account     string `json:"account"`
	SessionOpen bool   `json:"sessionOpen"`
	Logins      int64  `json:"logins"`
	Unreleased  int64  `json:"unreleased"`
	Recoveries  int64  `json:"recoveries"`
}

func (a *App) authView() AuthView {
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.sessions.Stats()
	return AuthView{
		State:       a.authState,
		Message:     a.authMessage,
		Remembered:  a.remembered,
		Account:     a.store.Account(),
		SessionOpen: st.Open,
		Logins:      st.Logins,
		Unreleased:  st.Unreleased,
		Recoveries:  st.Recoveries,
	}
}

func (a *App) setAuth(state, message string) {
	a.mu.Lock()
	a.authState, a.authMessage = state, message
	a.mu.Unlock()
	a.emit(EventAuth, a.authView())
}

// GetAuth returns the current sign-in state.
func (a *App) GetAuth() AuthView { return a.authView() }

// SignIn verifies password with one authenticated call and, if remember is
// set, stores it in Windows Credential Manager. A rejected password is not
// retried.
func (a *App) SignIn(password string, remember bool) AuthView {
	if password == "" {
		a.setAuth(AuthSignedOut, "Enter the admin password.")
		return a.authView()
	}
	a.setAuth(AuthChecking, "")
	releaseCtx, cancelRelease := context.WithTimeout(a.ctx, 3*time.Second)
	_ = a.sessions.Release(releaseCtx)
	cancelRelease()

	a.mu.Lock()
	a.password = password
	a.mu.Unlock()
	a.sessions.ResetAuth()

	ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
	defer cancel()
	err := a.sessions.WithSession(ctx, func(ctx context.Context, s *sysbus.Session) error {
		_, err := kpnbox.GetMemoryStatus(ctx, s) // authenticated-only: proves admin rights
		return err
	})
	if err != nil {
		a.mu.Lock()
		a.password = ""
		a.mu.Unlock()
		state := AuthSignedOut
		if errors.Is(err, sysbus.ErrAuth) {
			state = AuthRejected
		}
		// Raw error: these strings carry service, method, status and code, never the request body.
		a.log.Info("sign-in failed", "state", state, "err", err.Error())
		a.setAuth(state, signInError(err))
		return a.authView()
	}

	message := ""
	if remember {
		if serr := a.store.Set(password); serr != nil {
			message = "Signed in, but the password could not be saved to Credential Manager."
			remember = false
		}
	} else {
		_ = a.store.Delete()
	}
	a.mu.Lock()
	a.remembered = remember
	a.mu.Unlock()
	a.markRejected(false)
	a.log.Info("signed in", "remembered", remember)
	a.setAuth(AuthSignedIn, message)
	a.kickTier2(true)
	return a.authView()
}

// SignOut releases the session and forgets the in-memory password. With
// forget set it also deletes the stored password.
func (a *App) SignOut(forget bool) AuthView {
	// Drop the password and state first, so a poll that starts while the
	// release is in flight cannot log in again and park a fresh context.
	a.mu.Lock()
	a.password = ""
	a.authState, a.authMessage = AuthSignedOut, ""
	a.latestLive, a.latestInv, a.hasInventory = nil, nil, false
	a.latestWifi, a.latestSec, a.lastWifi, a.lastSec = nil, nil, nil, nil
	if forget {
		a.remembered = false
	}
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(a.ctx, 3*time.Second)
	defer cancel()
	_ = a.sessions.Release(ctx) // waits for an in-flight batch, then logs out
	if forget {
		_ = a.store.Delete()
		a.markRejected(false)
	}
	a.rates.MarkGap(time.Now())
	a.sessions.ResetAuth()
	a.log.Info("signed out", "forget", forget)
	a.setAuth(AuthSignedOut, "")
	return a.authView()
}

// GetLive returns the latest throughput and memory view, or nil.
func (a *App) GetLive() *LiveView {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.latestLive
}

// GetInventory returns the latest devices, DHCP and uptime view, or nil.
func (a *App) GetInventory() *InventoryView {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.latestInv
}

// RefreshInventory asks for an immediate devices and DHCP poll.
func (a *App) RefreshInventory() { a.kickTier2(true) }

// SetVisible is called by the frontend on visibilitychange. While hidden the
// app stops authenticated polling and releases its context.
func (a *App) SetVisible(visible bool) {
	a.mu.Lock()
	changed := a.visible != visible
	a.visible = visible
	a.mu.Unlock()
	if changed {
		a.log.Info("visibility", "visible", visible)
		// Wake the poll loop either way: on show it polls at once, on hide it
		// releases the session now instead of at the next 5 s tick.
		a.kickTier2(false)
	}
}

func (a *App) kickTier2(inventory bool) {
	if inventory {
		a.mu.Lock()
		a.invRequested = true
		a.mu.Unlock()
	}
	select {
	case a.kick <- struct{}{}:
	default:
	}
}

// ---- Tier 2 polling ----

// hidden reports whether nobody can see the window: the frontend said so, or
// the window is minimized (checked directly, in case no visibility event fires).
func (a *App) hidden() bool {
	a.mu.Lock()
	visible := a.visible
	a.mu.Unlock()
	return !visible || runtime.WindowIsMinimised(a.ctx)
}

func (a *App) canPoll() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.password != "" && a.authState == AuthSignedIn
}

func (a *App) runTier2(ctx context.Context) {
	ticker := time.NewTicker(liveInterval)
	defer ticker.Stop()
	var (
		lastInv     time.Time
		lastPage    time.Time // last Wi-Fi or Security page batch
		lastWANIntf string
		backoff     time.Duration
		resumeAt    time.Time
		wasHidden   bool
		liveOK      bool // logged the first success since start or the last failure
		lastFailed  bool
	)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-a.kick:
			resumeAt = time.Time{} // an explicit request overrides the back-off
		}

		hidden := a.hidden()
		if hidden {
			if !wasHidden {
				a.log.Info("window hidden: releasing session")
				rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
				_ = a.sessions.Release(rctx)
				cancel()
				a.rates.MarkGap(time.Now())
			}
			wasHidden = true
			continue
		}
		wasHidden = false
		if !a.canPoll() || time.Now().Before(resumeAt) {
			continue
		}

		a.mu.Lock()
		invDue := a.invRequested || lastInv.IsZero() || time.Since(lastInv) >= inventoryInterval
		a.invRequested = false
		route := a.route
		pageDue := a.pageRequested || time.Since(lastPage) >= pageInterval
		a.pageRequested = false
		a.mu.Unlock()
		wifiDue := route == "wifi" && pageDue
		secDue := route == "security" && pageDue
		extMACs := a.extenderMACs()
		linkType := ""
		if t1 := a.GetTier1(); t1 != nil {
			linkType = t1.WAN.LinkType
		}
		wanIntf := kpnbox.WANInterfaceFor(linkType)
		if lastWANIntf != "" && wanIntf != lastWANIntf {
			a.rates.MarkGap(time.Now())
		}
		lastWANIntf = wanIntf

		var (
			live    kpnbox.Live
			inv     kpnbox.Inventory
			invErr  error
			wifi    kpnbox.WifiData
			wifiErr error
			sec     kpnbox.SecurityData
			secErr  error
		)
		bctx, cancel := context.WithTimeout(ctx, tier2Timeout)
		err := a.sessions.WithSession(bctx, func(ctx context.Context, s *sysbus.Session) error {
			var err error
			if live, err = kpnbox.FetchLiveFor(ctx, s, wanIntf); err != nil {
				return err
			}
			if invDue {
				inv, invErr = kpnbox.FetchInventory(ctx, s)
				if errors.Is(invErr, sysbus.ErrPermission) {
					return invErr
				}
			}
			if wifiDue {
				wifi, wifiErr = kpnbox.FetchWifi(ctx, s, extMACs)
				if errors.Is(wifiErr, sysbus.ErrPermission) {
					return wifiErr
				}
			}
			if secDue {
				sec, secErr = kpnbox.FetchSecurity(ctx, s)
				if errors.Is(secErr, sysbus.ErrPermission) {
					return secErr
				}
			}
			return nil
		})
		cancel()
		if ctx.Err() != nil {
			return
		}

		switch {
		case err == nil:
			backoff, lastFailed = 0, false
			if !liveOK {
				a.log.Info("live polling ok", "memory", live.MemoryErr == nil)
				liveOK = true
			}
			a.rates.Add(live.At, live.WAN.RxBytes, live.WAN.TxBytes)
			a.publishLive(live, "")
			if invDue {
				// Counted as an attempt either way, so a failing Devices:get is
				// retried on the inventory cadence, not on every live tick.
				lastInv = time.Now()
				if invErr == nil {
					a.log.Info("inventory ok", "devices", len(inv.Devices),
						"leases", len(inv.HomeLeases)+len(inv.GuestLeases), "uptime", inv.Device.UpTime)
					a.mu.Lock()
					a.lastInventory, a.hasInventory = inv, true
					a.mu.Unlock()
					a.publishInventory(inv, "")
				} else {
					a.log.Info("inventory failed", "err", invErr.Error())
					a.publishInventoryError(errorText(invErr))
				}
			}
			if wifiDue || secDue {
				lastPage = time.Now()
			}
			if wifiDue {
				a.publishWifi(wifi, wifiErr)
			}
			if secDue {
				a.publishSecurity(sec, secErr)
			}

		case errors.Is(err, sysbus.ErrAuth):
			a.mu.Lock()
			a.password = ""
			remembered := a.remembered
			a.mu.Unlock()
			if remembered {
				a.markRejected(true) // not sent again on the next start
			}
			a.log.Info("password rejected; polling stopped", "err", err.Error())
			liveOK = false
			a.setAuth(AuthRejected, "The box rejected the saved password. Sign in again.")
			a.rates.MarkGap(time.Now())

		case errors.Is(err, sysbus.ErrAuthRequired):
			a.setAuth(AuthSignedOut, "")

		default:
			// Error 13 after a fresh login, a timeout, or the box being unreachable:
			// back off so the app and a browser session cannot keep kicking each other.
			backoff = nextBackoff(backoff)
			resumeAt = time.Now().Add(backoff)
			a.rates.MarkGap(time.Now())
			msg := errorText(err)
			if errors.Is(err, sysbus.ErrPermission) {
				msg = "The box refused the admin session (another login may have replaced it)."
			}
			a.log.Info("tier2 failed", "err", err.Error(), "backoff", backoff)
			liveOK = false
			if !lastFailed || backoff >= 30*time.Second {
				a.publishLive(kpnbox.Live{}, msg+" Retrying in "+backoff.Round(time.Second).String()+".")
			}
			lastFailed = true
		}
	}
}

func nextBackoff(b time.Duration) time.Duration {
	switch {
	case b == 0:
		return 15 * time.Second
	case b*2 > maxBackoff:
		return maxBackoff
	default:
		return b * 2
	}
}

func (a *App) publishLive(l kpnbox.Live, errMsg string) {
	points, cur, hasCur, rx, tx := a.rates.Snapshot()
	v := newLiveView(l, errMsg, points, cur, hasCur, rx, tx)
	a.mu.Lock()
	if errMsg != "" && a.latestLive != nil {
		// Keep the last good memory reading next to the error.
		v.Memory = a.latestLive.Memory
	}
	a.latestLive = &v
	a.mu.Unlock()
	a.emit(EventLive, v)
}

func (a *App) extenderPorts() map[string]string {
	ports := map[string]string{}
	if t1 := a.GetTier1(); t1 != nil {
		for _, e := range t1.Extenders {
			if e.Interface != "" {
				ports[e.Interface] = e.Model
			}
		}
	}
	return ports
}

func (a *App) gatewayProductClass() string {
	if t1 := a.GetTier1(); t1 != nil {
		return t1.Gateway.ProductClass
	}
	return ""
}

func (a *App) extenderProductClass(mac string) string {
	want := kpnbox.NormalizeMAC(mac)
	if t1 := a.GetTier1(); t1 != nil {
		for _, e := range t1.Extenders {
			if kpnbox.NormalizeMAC(e.MAC) == want {
				return e.productClass
			}
		}
	}
	return ""
}

func (a *App) publishInventory(inv kpnbox.Inventory, errMsg string) {
	v := newInventoryView(inv, a.extenderPorts(), errMsg)
	a.mu.Lock()
	a.latestInv = &v
	a.mu.Unlock()
	a.emit(EventInventory, v)
}

func (a *App) publishInventoryError(msg string) {
	a.mu.Lock()
	inv, ok := a.lastInventory, a.hasInventory
	a.mu.Unlock()
	if !ok {
		inv = kpnbox.Inventory{At: time.Now()}
	}
	a.publishInventory(inv, msg)
}

func signInError(err error) string {
	switch {
	case errors.Is(err, sysbus.ErrAuth):
		return "The box rejected this password."
	case errors.Is(err, sysbus.ErrConnection), errors.Is(err, sysbus.ErrTimeout):
		return "The box could not be reached. Check that this PC is on its network."
	case errors.Is(err, sysbus.ErrPermission):
		return "The box accepted the login but refused admin access."
	}
	return "Sign-in failed: " + errorText(err)
}
