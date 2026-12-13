// Package secrets keeps the box admin password in the OS credential store
// (Windows Credential Manager on Windows). The password never touches disk in
// plain text and is never handed to the frontend.
package secrets

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/zalando/go-keyring"
)

// Service is the credential name prefix shown in Credential Manager.
const Service = "KPNBoxDesktop"

// ErrNotFound means no password is stored for the box.
var ErrNotFound = errors.New("secrets: no stored password")

// Store reads and writes one box's password.
type Store interface {
	Get() (string, error)
	Set(password string) error
	Delete() error
}

// Keyring stores the password for one username at one box.
type Keyring struct {
	account string
}

// NewKeyring returns the store for username at boxURL, keyed "admin@192.168.2.254".
func NewKeyring(username, boxURL string) *Keyring {
	host := boxURL
	if u, err := url.Parse(boxURL); err == nil && u.Host != "" {
		host = u.Host
	}
	return &Keyring{account: username + "@" + strings.ToLower(host)}
}

// Account is the credential's user field, for display.
func (k *Keyring) Account() string { return k.account }

// Get returns the stored password or ErrNotFound.
func (k *Keyring) Get() (string, error) {
	pw, err := keyring.Get(Service, k.account)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("secrets: read credential: %w", err)
	}
	return pw, nil
}

// Set stores or replaces the password.
func (k *Keyring) Set(password string) error {
	if err := keyring.Set(Service, k.account, password); err != nil {
		return fmt.Errorf("secrets: write credential: %w", err)
	}
	return nil
}

// Delete removes the stored password; a missing entry is not an error.
func (k *Keyring) Delete() error {
	err := keyring.Delete(Service, k.account)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("secrets: delete credential: %w", err)
	}
	return nil
}

// Memory is an in-process Store for tests and for "do not remember" sign-ins.
type Memory struct {
	pw  string
	set bool
}

func (m *Memory) Get() (string, error) {
	if !m.set {
		return "", ErrNotFound
	}
	return m.pw, nil
}

func (m *Memory) Set(password string) error {
	m.pw, m.set = password, true
	return nil
}

func (m *Memory) Delete() error {
	m.pw, m.set = "", false
	return nil
}
