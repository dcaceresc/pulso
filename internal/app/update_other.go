//go:build !windows

package app

import "os"

func replacePulsoExecutable(staged, target string) error {
	return os.Rename(staged, target)
}
