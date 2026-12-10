package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsUpdateRestoresExecutableWhenReplacementFails(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, pulsoExecutableName())
	if err := os.WriteFile(target, []byte("working executable"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := replacePulsoExecutable(filepath.Join(dir, "missing.exe"), target); err == nil {
		t.Fatal("expected installation to fail")
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "working executable" {
		t.Fatalf("previous executable=%q error=%v", data, err)
	}
	if _, err := os.Stat(target + ".pulso-old"); !os.IsNotExist(err) {
		t.Fatalf("unexpected backup after successful restoration: %v", err)
	}
}
