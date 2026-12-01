package spotify

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/dcaceresc/pulso/internal/secret"
)

// setClientIDConfigDir redirige el directorio de configuración del usuario a un
// directorio temporal para que las pruebas no toquen el archivo legacy real.
func setClientIDConfigDir(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Unix
	t.Setenv("HOME", dir)
}

// useClientIDStore sustituye el almacén del Client ID por uno en memoria y lo
// restaura al terminar, para no tocar el almacén real del sistema.
func useClientIDStore(t *testing.T, load func(string) string, save func(string, string) error, del func(string) error) {
	t.Helper()
	oldLoad, oldSave, oldDelete := clientIDSecrets.load, clientIDSecrets.save, clientIDSecrets.delete
	clientIDSecrets.load, clientIDSecrets.save, clientIDSecrets.delete = load, save, del
	t.Cleanup(func() {
		clientIDSecrets.load, clientIDSecrets.save, clientIDSecrets.delete = oldLoad, oldSave, oldDelete
	})
}

func writeLegacyClientID(t *testing.T, dir, raw string) string {
	t.Helper()
	path := filepath.Join(dir, "pulso", "client-id")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestClientIDRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pulso", "client-id")
	if got := loadClientIDAt(path); got != "" {
		t.Fatalf("missing file returned %q", got)
	}
	const want = "0123456789ABCDEF0123456789abcdef"
	if err := saveClientIDAt(path, "  "+want+"  "); err != nil {
		t.Fatal(err)
	}
	if got, lowered := loadClientIDAt(path), strings.ToLower(want); got != lowered {
		t.Fatalf("loaded %q, want %q", got, lowered)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm()&0o077 != 0 {
			t.Fatalf("client id is not private: %v %v", info, err)
		}
	}
	if err := saveClientIDAt(path, strings.Repeat("a", 65)); err == nil {
		t.Fatal("saved an oversized client id")
	}
	if err := saveClientIDAt(path, strings.Repeat("a", 31)); err == nil {
		t.Fatal("saved an undersized client id")
	}
	if err := saveClientIDAt(path, "5o1eist-key-0123456789abcdef012345"); err == nil {
		t.Fatal("saved a value that is not a Spotify client id")
	}
	if err := saveClientIDAt(path, "bad id\n"); err == nil {
		t.Fatal("saved a client id with unsafe characters")
	}
}

func TestLoadClientIDMigratesLegacyFile(t *testing.T) {
	dir := t.TempDir()
	setClientIDConfigDir(t, dir)
	const want = "0123456789abcdef0123456789abcdef"
	var savedName, savedValue string
	useClientIDStore(t,
		func(string) string { return "" },
		func(name, value string) error { savedName, savedValue = name, value; return nil },
		func(string) error { return nil },
	)
	legacy := writeLegacyClientID(t, dir, "  "+strings.ToUpper(want)+"  ")

	if got := LoadClientID(); got != want {
		t.Fatalf("LoadClientID = %q, want %q", got, want)
	}
	if savedName != secret.NameSpotifyClientID || savedValue != want {
		t.Fatalf("saved = %q, %q; want %q, %q", savedName, savedValue, secret.NameSpotifyClientID, want)
	}
	if _, err := os.Lstat(legacy); !os.IsNotExist(err) {
		t.Fatalf("legacy file was not removed: %v", err)
	}
}

func TestLoadClientIDPrefersStoreOverLegacyFile(t *testing.T) {
	dir := t.TempDir()
	setClientIDConfigDir(t, dir)
	const stored = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	useClientIDStore(t,
		func(name string) string { return stored },
		func(name, value string) error { t.Fatal("store was written while a value existed"); return nil },
		func(string) error { return nil },
	)
	legacy := writeLegacyClientID(t, dir, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	if got := LoadClientID(); got != stored {
		t.Fatalf("LoadClientID = %q, want the stored %q", got, stored)
	}
	if _, err := os.Lstat(legacy); err != nil {
		t.Fatalf("legacy file should remain untouched: %v", err)
	}
}

func TestLoadClientIDRejectsInvalidLegacyFile(t *testing.T) {
	dir := t.TempDir()
	setClientIDConfigDir(t, dir)
	saved := false
	useClientIDStore(t,
		func(string) string { return "" },
		func(name, value string) error { saved = true; return nil },
		func(string) error { return nil },
	)
	legacy := writeLegacyClientID(t, dir, "not-a-32-hex-client-id")
	if got := LoadClientID(); got != "" {
		t.Fatalf("LoadClientID = %q, want empty for an invalid legacy file", got)
	}
	if saved {
		t.Fatal("an invalid legacy file was migrated")
	}
	if _, err := os.Lstat(legacy); err != nil {
		t.Fatalf("invalid legacy file should remain: %v", err)
	}
}

func TestSaveClientIDUsesStore(t *testing.T) {
	dir := t.TempDir()
	setClientIDConfigDir(t, dir)
	const want = "0123456789abcdef0123456789abcdef"
	var savedName, savedValue string
	useClientIDStore(t,
		func(string) string { return "" },
		func(name, value string) error { savedName, savedValue = name, value; return nil },
		func(string) error { return nil },
	)
	if err := SaveClientID("  " + strings.ToUpper(want) + "  "); err != nil {
		t.Fatal(err)
	}
	if savedName != secret.NameSpotifyClientID || savedValue != want {
		t.Fatalf("saved = %q, %q; want %q, %q", savedName, savedValue, secret.NameSpotifyClientID, want)
	}
	if _, err := os.Lstat(filepath.Join(dir, "pulso", "client-id")); !os.IsNotExist(err) {
		t.Fatalf("SaveClientID wrote a legacy file: %v", err)
	}
}

func TestSaveClientIDRejectsInvalidValues(t *testing.T) {
	useClientIDStore(t,
		func(string) string { return "" },
		func(name, value string) error { t.Fatal("invalid value reached the store"); return nil },
		func(string) error { return nil },
	)
	for _, bad := range []string{
		strings.Repeat("a", 31),
		strings.Repeat("a", 33),
		"not-a-32-hex-client-id-0000000000",
		"0123456789abcdef0123456789abcde\n",
	} {
		if err := SaveClientID(bad); err == nil {
			t.Fatalf("SaveClientID(%q) succeeded", bad)
		}
	}
}

func TestClearClientIDDeletesStoreAndLegacyFile(t *testing.T) {
	dir := t.TempDir()
	setClientIDConfigDir(t, dir)
	deleted := ""
	useClientIDStore(t,
		func(string) string { return "" },
		func(string, string) error { return nil },
		func(name string) error { deleted = name; return nil },
	)
	legacy := writeLegacyClientID(t, dir, "0123456789abcdef0123456789abcdef")
	if err := ClearClientID(); err != nil {
		t.Fatal(err)
	}
	if deleted != secret.NameSpotifyClientID {
		t.Fatalf("deleted = %q, want %q", deleted, secret.NameSpotifyClientID)
	}
	if _, err := os.Lstat(legacy); !os.IsNotExist(err) {
		t.Fatalf("legacy file was not removed: %v", err)
	}
}
