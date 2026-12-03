package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFailedSaveDoesNotApply(t *testing.T) {
	s := LoadConfig(filepath.Join(t.TempDir(), "missing-dir", "config.json"))
	before := s.Get()
	c := before
	c.Size = 100
	if _, err := s.Update(c); err == nil {
		t.Fatal("expected a write error")
	}
	if s.Get().Size != before.Size {
		t.Fatalf("config changed although the save failed: %d", s.Get().Size)
	}
}

func TestUnreadableConfigIsNotOverwritten(t *testing.T) {
	// A directory in place of the file: it exists but cannot be read.
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	s := LoadConfig(path)
	if s.LoadError() == "" {
		t.Fatal("load error not reported")
	}
	if _, err := s.Update(DefaultConfig()); err == nil {
		t.Fatal("unreadable config was overwritten")
	}
}

func TestConfigBackedUpAfterLoadError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"version":2,"size":99}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// Simulate a file that was locked at startup and is readable now.
	s := &ConfigStore{path: path, cfg: DefaultConfig(), loadErr: errors.New("locked")}
	if _, err := s.Update(DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path + ".yedek"); err != nil || string(b) != `{"version":2,"size":99}` {
		t.Fatalf("backup = %q, %v", b, err)
	}
	if s.LoadError() != "" {
		t.Fatal("load error not cleared after a successful save")
	}
}
