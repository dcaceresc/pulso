// Package secret guarda la clave de Soloist en el almacén seguro del sistema,
// solo después de que el usuario autorice guardarla.
package secret

// Save guarda la clave en el almacén seguro del sistema.
func Save(key string) error {
	return saveKey(key)
}

// Load devuelve la clave guardada, o "" cuando no hay ninguna o no se puede leer.
func Load() string {
	return loadKey()
}

// Delete borra la clave guardada. No falla si ya no existe.
func Delete() error {
	return deleteKey()
}
