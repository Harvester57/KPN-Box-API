package main

import (
	"time"

	"kpnbox-desktop/internal/kpnbox"
)

// SetRoute tells the app which page is open. The Wi-Fi and Security batches
// run only while their page is shown, so the box is not polled for them in
// the background.
func (a *App) SetRoute(route string) {
	a.mu.Lock()
	changed := a.route != route
	a.route = route
	if changed && (route == "wifi" || route == "security") {
		a.pageRequested = true
	}
	a.mu.Unlock()
	if changed && (route == "wifi" || route == "security") {
		a.kickTier2(false)
	}
}

// RefreshPage fetches the open page's data now.
func (a *App) RefreshPage() {
	a.mu.Lock()
	a.pageRequested = true
	a.mu.Unlock()
	a.kickTier2(false)
}

// GetWifi returns the latest Wi-Fi & mesh view, or nil.
func (a *App) GetWifi() *WifiView {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.latestWifi
}

// GetSecurity returns the latest Security view, or nil.
func (a *App) GetSecurity() *SecurityView {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.latestSec
}

func (a *App) extenderMACs() []string {
	t1 := a.GetTier1()
	if t1 == nil {
		return nil
	}
	macs := make([]string, 0, len(t1.Extenders))
	for _, e := range t1.Extenders {
		if e.MAC != "" {
			macs = append(macs, e.MAC)
		}
	}
	return macs
}

func (a *App) extenderViews() []ExtenderView {
	if t1 := a.GetTier1(); t1 != nil {
		return t1.Extenders
	}
	return nil
}

// publishWifi emits the page. When the batch failed outright it re-sends the
// last good data with the error, so the page keeps its content.
func (a *App) publishWifi(d kpnbox.WifiData, err error) {
	msg := ""
	if err != nil {
		msg = errorText(err)
		a.log.Info("wifi page failed", "err", err.Error())
		a.mu.Lock()
		if a.lastWifi != nil {
			d = *a.lastWifi
		} else {
			d = kpnbox.WifiData{At: time.Now()}
		}
		a.mu.Unlock()
	}
	v := newWifiView(d, a.extenderViews(), msg)
	a.mu.Lock()
	if err == nil {
		a.lastWifi = &d
	}
	a.latestWifi = &v
	a.mu.Unlock()
	a.emit(EventWifi, v)
}

func (a *App) publishSecurity(d kpnbox.SecurityData, err error) {
	msg := ""
	if err != nil {
		msg = errorText(err)
		a.log.Info("security page failed", "err", err.Error())
		a.mu.Lock()
		if a.lastSec != nil {
			d = *a.lastSec
		} else {
			d = kpnbox.SecurityData{At: time.Now()}
		}
		a.mu.Unlock()
	}
	a.mu.Lock()
	names := map[string]string{}
	if a.hasInventory {
		names = deviceNames(a.lastInventory)
	}
	a.mu.Unlock()
	v := newSecurityView(d, names, msg)
	a.mu.Lock()
	if err == nil {
		a.lastSec = &d
	}
	a.latestSec = &v
	a.mu.Unlock()
	a.emit(EventSecurity, v)
}
