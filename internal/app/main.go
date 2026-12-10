package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/dcaceresc/pulso/internal/config"
	"github.com/dcaceresc/pulso/internal/soloist"
	"github.com/dcaceresc/pulso/internal/ui"
)

const usage = `Pulso — Spotify in the terminal

Usage:
  pulso                          Open the Soloist setup wizard
  pulso doctor [--data-dir PATH]  Report local Soloist status
  pulso version                  Show the installed Pulso version
  pulso update                   Install the latest published Pulso version
  pulso uninstall                Delete Pulso and Soloist files (asks first)
  pulso --help                   Show this help
`

type commandDeps struct {
	setup     func(io.Writer) error
	uninstall func(io.Reader, io.Writer, io.Writer) int
	update    func(io.Writer, io.Writer) int
	find      func() (string, error)
	probe     func(context.Context, string, []string, io.Writer, io.Writer) error
}

// Main runs the pulso command with args and returns its exit code.
func Main(args []string, stdout, stderr io.Writer) int {
	return run(args, stdout, stderr, commandDeps{
		setup: runSetup,
		uninstall: func(stdin io.Reader, stdout, stderr io.Writer) int {
			return runUninstall(stdin, stdout, stderr, newUninstallDeps())
		},
		update: func(stdout, stderr io.Writer) int {
			return runUpdate(stdout, stderr, config.Load(), ui.Version(), newUpdateDeps())
		},
		find: findSoloist,
		probe: func(ctx context.Context, path string, args []string, stdout, stderr io.Writer) error {
			cmd := exec.CommandContext(ctx, path, args...)
			cmd.Stdout, cmd.Stderr = stdout, stderr
			return cmd.Run()
		},
	})
}

func run(args []string, stdout, stderr io.Writer, deps commandDeps) int {
	if len(args) == 0 {
		if err := deps.setup(stdout); err != nil {
			fmt.Fprintln(stderr, "Could not open the Pulso setup wizard. Run pulso doctor.")
			return 1
		}
		return 0
	}
	if len(args) == 1 {
		switch args[0] {
		case "--help", "-h":
			fmt.Fprint(stdout, usage)
			return 0
		case "version":
			fmt.Fprintln(stdout, ui.Version())
			return 0
		case "update":
			return deps.update(stdout, stderr)
		case "uninstall":
			return deps.uninstall(os.Stdin, stdout, stderr)
		}
	}
	if args[0] != "doctor" || (len(args) != 1 && (len(args) != 3 || args[1] != "--data-dir" || args[2] == "")) {
		fmt.Fprintln(stderr, "Invalid arguments. Run pulso --help.")
		return 2
	}

	path, err := deps.find()
	if err != nil {
		fmt.Fprintf(stderr, "Could not locate Soloist: %v\n", err)
		return 1
	}
	if path == "" {
		fmt.Fprintf(stderr, "Soloist not found. Install it from %s\n", soloist.DownloadsURL)
		return 1
	}
	fmt.Fprintf(stdout, "Soloist: %s\n", path)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := deps.probe(ctx, path, append([]string{"ctl", "status"}, args[1:]...), stdout, stderr); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		fmt.Fprintf(stderr, "Soloist status check failed: %v\n", err)
		return 1
	}
	return 0
}

func findSoloist() (string, error) {
	if path, err := exec.LookPath("soloist"); err == nil {
		return path, nil
	}

	path, err := managedSoloistPath()
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	switch {
	case os.IsNotExist(err):
		return "", nil
	case err != nil:
		return "", err
	case !info.Mode().IsRegular():
		return "", fmt.Errorf("%s is not a regular file", path)
	default:
		return path, nil
	}
}

func managedSoloistPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	name := "soloist"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(configDir, "pulso", "bin", name), nil
}
