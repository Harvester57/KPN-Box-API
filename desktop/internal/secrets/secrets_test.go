package secrets

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestAccountName(t *testing.T) {
	for in, want := range map[string]string{
		"http://192.168.2.254": "admin@192.168.2.254",
		"http://MijnModem.KPN": "admin@mijnmodem.kpn",
		"192.168.2.254":        "admin@192.168.2.254",
	} {
		if got := NewKeyring("admin", in).Account(); got != want {
			t.Errorf("NewKeyring(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestKeyringRoundTrip(t *testing.T) {
	keyring.MockInit() // never touches the real Credential Manager
	k := NewKeyring("admin", "http://192.0.2.1")
	if _, err := k.Get(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty store err = %v", err)
	}
	if err := k.Set("s3cret"); err != nil {
		t.Fatal(err)
	}
	if pw, err := k.Get(); err != nil || pw != "s3cret" {
		t.Fatalf("Get = %q, %v", pw, err)
	}
	if err := k.Delete(); err != nil {
		t.Fatal(err)
	}
	if err := k.Delete(); err != nil {
		t.Fatalf("deleting a missing entry must succeed: %v", err)
	}
	if _, err := k.Get(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after Delete err = %v", err)
	}
}
