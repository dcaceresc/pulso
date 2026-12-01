//go:build windows

package secret

import (
	"fmt"
	"testing"
)

// useTestStore dirige el almacén a una credencial genérica de prueba con nombre
// único y la borra al terminar, para no tocar la credencial real de Pulso.
func useTestStore(t *testing.T) {
	t.Helper()
	unique := fmt.Sprintf("pulso:soloist-key-test-%s", t.Name())
	previous := target
	target = func() string { return unique }
	t.Cleanup(func() {
		_ = deleteKey()
		target = previous
	})
}
