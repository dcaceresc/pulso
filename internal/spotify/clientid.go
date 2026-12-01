package spotify

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/dcaceresc/pulso/internal/secret"
)

const (
	clientIDLimit     = 64
	clientIDHexLength = 32
)

// clientIDSecrets es el almacén que respalda el Client ID. Es una variable para
// que las pruebas lo sustituyan por un almacén en memoria y no toquen el real.
var clientIDSecrets = struct {
	load   func(name string) string
	save   func(name, value string) error
	delete func(name string) error
}{
	load:   secret.Load,
	save:   secret.Save,
	delete: secret.Delete,
}

// LoadClientID remembers only the public Spotify Client ID. Access tokens are
// never written; a missing or unusable value simply means "ask again". The
// value lives in the system credential store; a previous client-id file is
// migrated on first load and then removed.
func LoadClientID() string {
	if id := clientIDSecrets.load(secret.NameSpotifyClientID); id != "" {
		return id
	}
	// Migración del archivo previo: solo se acepta un valor que NormalizeClientID
	// valide, y el archivo se borra después de guardarlo en el almacén.
	path, err := clientIDPath()
	if err != nil {
		return ""
	}
	id := loadClientIDAt(path)
	if id == "" {
		return ""
	}
	if err := clientIDSecrets.save(secret.NameSpotifyClientID, id); err != nil {
		// El valor sigue siendo válido para esta sesión aunque no se haya podido
		// migrar; el próximo arranque vuelve a intentarlo.
		return id
	}
	_ = os.Remove(path)
	return id
}

func SaveClientID(id string) error {
	normalized, ok := NormalizeClientID(id)
	if !ok {
		return errors.New("invalid Spotify Client ID")
	}
	return clientIDSecrets.save(secret.NameSpotifyClientID, normalized)
}

func clientIDPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "pulso", "client-id"), nil
}

// ClientIDPath expone la ruta resuelta del archivo legacy para que la
// desinstalación pueda informarlo y borrarlo sin repetir la resolución.
func ClientIDPath() (string, error) {
	return clientIDPath()
}

func loadClientIDAt(path string) string {
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() || info.Size() > clientIDLimit {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	id, ok := NormalizeClientID(string(data))
	if !ok {
		return ""
	}
	return id
}

func saveClientIDAt(path, raw string) error {
	id, ok := NormalizeClientID(raw)
	if !ok {
		return errors.New("invalid Spotify Client ID")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	stage, err := os.CreateTemp(dir, ".client-id-*")
	if err != nil {
		return err
	}
	defer os.Remove(stage.Name())
	defer stage.Close()
	if err := stage.Chmod(0600); err != nil {
		return err
	}
	if _, err := stage.WriteString(id); err != nil {
		return err
	}
	if err := stage.Sync(); err != nil {
		return err
	}
	if err := stage.Close(); err != nil {
		return err
	}
	return os.Rename(stage.Name(), path)
}

// A Client ID is public, but Spotify only accepts its own shape: 32 hex
// characters. Rejecting anything else keeps a mistyped Soloist key from
// reaching the authorization page.
func NormalizeClientID(raw string) (string, bool) {
	id := strings.ToLower(strings.TrimSpace(raw))
	if len(id) != clientIDHexLength {
		return "", false
	}
	for _, r := range id {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return "", false
		}
	}
	return id, true
}

// ClearClientID forgets a rejected Client ID so the next attempt asks again.
// It deletes both the credential and any previous client-id file.
func ClearClientID() error {
	if err := clientIDSecrets.delete(secret.NameSpotifyClientID); err != nil {
		return err
	}
	path, err := clientIDPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
