package settings

import (
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	f := At(filepath.Join(t.TempDir(), "sub", "state.json"))
	s, err := f.Load()
	if err != nil || s.RejectedAccount != "" {
		t.Fatalf("missing file: %+v %v", s, err)
	}
	if err := f.Update(func(s *State) { s.RejectedAccount = "admin@192.168.2.254" }); err != nil {
		t.Fatal(err)
	}
	if s, _ := f.Load(); s.RejectedAccount != "admin@192.168.2.254" {
		t.Fatalf("after set: %+v", s)
	}
	if err := f.Update(func(s *State) { s.RejectedAccount = "" }); err != nil {
		t.Fatal(err)
	}
	if s, _ := f.Load(); s.RejectedAccount != "" {
		t.Fatalf("after clear: %+v", s)
	}
}
