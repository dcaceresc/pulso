//go:build !windows

package secret

import (
	"os"
	"path/filepath"
	"testing"
)

// useTestStore dirige el almacén a un directorio temporal que aún no existe.
func useTestStore(t *testing.T) {
	t.Helper()
	base := filepath.Join(t.TempDir(), "pulso")
	previous := dir
	dir = func() (string, error) { return base, nil }
	t.Cleanup(func() { dir = previous })
}

// linkStore deja un symlink en el lugar del almacén y devuelve su destino.
func linkStore(t *testing.T) string {
	t.Helper()
	useTestStore(t)
	path, err := keyPath(NameSoloistKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("spak_outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, path); err != nil {
		t.Fatal(err)
	}
	return outside
}

func TestStoreLoadIgnoresSymlink(t *testing.T) {
	linkStore(t)
	if got := Load(NameSoloistKey); got != "" {
		t.Fatalf("Load through a symlink = %q, want \"\"", got)
	}
}

func TestStoreSaveReplacesSymlinkWithoutFollowing(t *testing.T) {
	outside := linkStore(t)
	if err := Save(NameSoloistKey, "spak_fixture-key"); err != nil {
		t.Fatal(err)
	}
	if got := Load(NameSoloistKey); got != "spak_fixture-key" {
		t.Fatalf("Load after Save = %q", got)
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "spak_outside" {
		t.Fatalf("symlink target was modified: %q, %v", data, err)
	}
	path, err := keyPath(NameSoloistKey)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("store entry is not a regular file: %v, %v", info, err)
	}
}

func TestStoreFilePermissions(t *testing.T) {
	useTestStore(t)
	if err := Save(NameSoloistKey, "spak_fixture-key"); err != nil {
		t.Fatal(err)
	}
	path, err := keyPath(NameSoloistKey)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0600 {
		t.Fatalf("file mode = %o, want 0600", mode)
	}
	dirInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if mode := dirInfo.Mode().Perm(); mode != 0700 {
		t.Fatalf("directory mode = %o, want 0700", mode)
	}
}
