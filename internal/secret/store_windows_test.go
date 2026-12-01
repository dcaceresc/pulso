//go:build windows

package secret

import (
	"fmt"
	"testing"
)

// useTestStore dirige el almacén a credenciales genéricas de prueba con nombre
// único y las borra al terminar, para no tocar las credenciales reales de Pulso.
func useTestStore(t *testing.T) {
	t.Helper()
	previous := target
	target = func(name string) string {
		return fmt.Sprintf("pulso:%s-test-%s", name, t.Name())
	}
	t.Cleanup(func() {
		_ = deleteSecret(NameSoloistKey)
		_ = deleteSecret(NameSpotifyClientID)
		target = previous
	})
}
