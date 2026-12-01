//go:build !windows

package secret

import (
	"os"
	"path/filepath"
)

// secretReadLimit acota la lectura para no aceptar archivos ajenos de gran tamaño.
const secretReadLimit = 4096

// fileName es el nombre del archivo 0600 del almacén (S4).
const fileName = "soloist-key"

// dir resuelve el directorio base del almacén. Es una variable para que las
// pruebas la sustituyan por un directorio temporal.
var dir = defaultDir

// defaultDir ubica el almacén en el directorio de configuración del usuario (S4).
func defaultDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "pulso"), nil
}

func saveKey(key string) error {
	path, err := keyPath()
	if err != nil {
		return err
	}
	return writeFileAtomic(path, []byte(key))
}

func loadKey() string {
	path, err := keyPath()
	if err != nil {
		return ""
	}
	return string(readSecretFile(path))
}

func deleteKey() error {
	path, err := keyPath()
	if err != nil {
		return err
	}
	return deleteAt(path)
}

// keyPath junta el directorio base con el nombre de archivo.
func keyPath() (string, error) {
	base, err := dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, fileName), nil
}

func deleteAt(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// writeFileAtomic escribe junto a su destino y renombra, para que un fallo no
// deje una clave a medias.
func writeFileAtomic(path string, data []byte) error {
	base := filepath.Dir(path)
	if err := os.MkdirAll(base, 0700); err != nil {
		return err
	}
	stage, err := os.CreateTemp(base, ".soloist-key-*")
	if err != nil {
		return err
	}
	defer os.Remove(stage.Name())
	defer stage.Close()
	if err := stage.Chmod(0600); err != nil {
		return err
	}
	if _, err := stage.Write(data); err != nil {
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

// readSecretFile lee el archivo del almacén solo cuando es un archivo regular y
// de tamaño acotado.
func readSecretFile(path string) []byte {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > secretReadLimit {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return data
}
