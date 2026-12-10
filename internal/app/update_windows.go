package app

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

func replacePulsoExecutable(staged, target string) error {
	backup := target + ".pulso-old"
	if previous, err := os.Lstat(backup); err == nil {
		// Windows libera el ejecutable anterior cuando termina su proceso.
		info, readErr := buildinfo.ReadFile(backup)
		if !previous.Mode().IsRegular() || readErr != nil || !isPulsoBuild(info) {
			return fmt.Errorf("the backup path is occupied by another file: %s", backup)
		}
		if err := os.Remove(backup); err != nil {
			return fmt.Errorf("remove the previous Pulso executable: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	// Mover sin sobrescribir evita sustituir un archivo creado por otro proceso.
	if err := moveUpdateFile(target, backup); err != nil {
		return err
	}
	if err := moveUpdateFile(staged, target); err != nil {
		if restoreErr := moveUpdateFile(backup, target); restoreErr != nil {
			return errors.Join(err, fmt.Errorf("restore the previous executable from %s: %w", backup, restoreErr))
		}
		return err
	}
	return nil
}

func moveUpdateFile(source, destination string) error {
	from, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	return windows.MoveFile(from, to)
}
