// Package secret guarda las credenciales de Pulso (la clave de Soloist y el
// Client ID de Spotify) en el almacén seguro del sistema, por nombre.
package secret

import "errors"

// Nombre de cada credencial que el almacén acepta. Cualquier otro nombre se
// rechaza para no guardar ni borrar credenciales ajenas por accidente.
const (
	NameSoloistKey      = "soloist-key"
	NameSpotifyClientID = "spotify-client-id"
)

// errUnknownName marca un nombre que el almacén no conoce.
var errUnknownName = errors.New("unknown credential name")

// Save guarda value bajo name. Rechaza los nombres que no son conocidos.
func Save(name, value string) error {
	if !knownName(name) {
		return errUnknownName
	}
	return saveSecret(name, value)
}

// Load devuelve el valor guardado bajo name, o "" cuando no hay ninguno o no
// se puede leer.
func Load(name string) string {
	if !knownName(name) {
		return ""
	}
	return loadSecret(name)
}

// Delete borra el valor guardado bajo name. No falla si ya no existe.
func Delete(name string) error {
	if !knownName(name) {
		return errUnknownName
	}
	return deleteSecret(name)
}

// knownName informa si name es una de las credenciales que Pulso administra.
func knownName(name string) bool {
	return name == NameSoloistKey || name == NameSpotifyClientID
}
