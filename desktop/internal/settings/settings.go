// Package settings persists small pieces of app state between runs in
// %APPDATA%\KPNBoxDesktop\state.json. It never holds credentials: the
// password lives in Windows Credential Manager (package secrets).
package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// State is what survives a restart.
type State struct {
	// RejectedAccount names the account (for example "admin@192.168.2.254")
	// whose saved password the box rejected. While set, the app does not send
	// that password again at start-up: each failed login increments the box's
	// persistent LoginFailureCounter, and a 401 may also mean a lockout.
	RejectedAccount string `json:"rejectedAccount,omitempty"`
}

// File reads and writes State at a fixed path.
type File struct {
	mu   sync.Mutex
	path string
}

// Default returns the per-user state file.
func Default() (*File, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	return At(filepath.Join(dir, "KPNBoxDesktop", "state.json")), nil
}

// At returns a state file at path.
func At(path string) *File { return &File{path: path} }

// Load returns the saved state, or the zero State if there is none.
func (f *File) Load() (State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var s State
	b, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	} else if err != nil {
		return s, err
	}
	return s, json.Unmarshal(b, &s)
}

// Update applies fn to the saved state and writes it back atomically.
func (f *File) Update(fn func(*State)) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	var s State
	if b, err := os.ReadFile(f.path); err == nil {
		_ = json.Unmarshal(b, &s) // a corrupt file is replaced
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	fn(&s)
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f.path)
}
