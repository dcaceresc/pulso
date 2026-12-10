package app

import (
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/dcaceresc/pulso/internal/config"
)

const (
	pulsoModule  = "github.com/dcaceresc/pulso"
	pulsoPackage = pulsoModule + "/cmd/pulso"
	updateLimit  = 10 * time.Minute
)

var errGoUnavailable = errors.New("Go executable not found")

type updateDeps struct {
	executable func() (string, error)
	runGo      func(context.Context, string, ...string) (string, error)
	buildInfo  func(string) (*debug.BuildInfo, error)
}

func newUpdateDeps() updateDeps {
	return updateDeps{executable: os.Executable, runGo: runUpdateGo, buildInfo: buildinfo.ReadFile}
}

func runUpdate(stdout, stderr io.Writer, p config.Preferences, current string, deps updateDeps) int {
	ctx, cancel := context.WithTimeout(context.Background(), updateLimit)
	defer cancel()
	next, err := updatePulso(ctx, current, deps)
	switch {
	case errors.Is(err, errGoUnavailable):
		fmt.Fprintln(stderr, p.Text("Install Go and add it to PATH to update Pulso.",
			"Instala Go y agrégalo a PATH para actualizar Pulso."))
		return 1
	case err != nil:
		fmt.Fprintf(stderr, p.Text("Could not update Pulso: %v\n", "No se pudo actualizar Pulso: %v\n"), err)
		return 1
	case next == "":
		fmt.Fprintf(stdout, p.Text("Pulso %s is up to date.\n", "Pulso %s ya está actualizado.\n"), current)
	default:
		fmt.Fprintf(stdout, p.Text("Pulso updated from %s to %s.\n", "Pulso se actualizó de %s a %s.\n"), current, next)
	}
	return 0
}

// updatePulso prepara y verifica el binario antes de tocar la instalación activa.
func updatePulso(ctx context.Context, current string, deps updateDeps) (string, error) {
	latest, err := deps.runGo(ctx, "", "list", "-m", "-f", "{{.Version}}", pulsoModule+"@latest")
	if err != nil {
		return "", fmt.Errorf("look up the latest release: %w", err)
	}
	latest = strings.TrimSpace(latest)
	newer, err := newerPulsoVersion(current, latest)
	if err != nil || !newer {
		return "", err
	}
	target, err := deps.executable()
	if err != nil {
		return "", fmt.Errorf("locate the running executable: %w", err)
	}
	target, original, err := resolveUpdateTarget(target)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(filepath.Dir(target), ".pulso-update-")
	if err != nil {
		return "", fmt.Errorf("prepare the update next to the running executable: %w", err)
	}
	defer os.Remove(dir)
	staged := filepath.Join(dir, pulsoExecutableName())
	defer os.Remove(staged)

	if _, err := deps.runGo(ctx, dir, "install", pulsoPackage+"@"+latest); err != nil {
		return "", fmt.Errorf("build Pulso %s: %w", latest, err)
	}
	info, err := deps.buildInfo(staged)
	if err != nil {
		return "", fmt.Errorf("read the new executable: %w", err)
	}
	if !isPulsoBuild(info) || info.Main.Version != latest || info.Main.Replace != nil {
		return "", fmt.Errorf("the new executable is not an official Pulso %s build", latest)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	installed, err := os.Lstat(target)
	if err != nil {
		return "", err
	}
	if !os.SameFile(original, installed) {
		return "", errors.New("the running executable changed during the update")
	}
	if err := replacePulsoExecutable(staged, target); err != nil {
		return "", fmt.Errorf("replace the running executable: %w", err)
	}
	return latest, nil
}

func resolveUpdateTarget(path string) (string, os.FileInfo, error) {
	info, err := os.Lstat(path)
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		path, err = filepath.EvalSymlinks(path)
		if err == nil {
			info, err = os.Lstat(path)
		}
	}
	if err != nil {
		return "", nil, fmt.Errorf("resolve the running executable: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", nil, errors.New("the running executable is not a regular file")
	}
	return path, info, nil
}

func isPulsoBuild(info *debug.BuildInfo) bool {
	return info != nil && info.Path == pulsoPackage && info.Main.Path == pulsoModule
}

func newerPulsoVersion(current, latest string) (bool, error) {
	before, err := pulsoVersionParts(current)
	if err != nil {
		return false, err
	}
	after, err := pulsoVersionParts(latest)
	if err != nil {
		return false, err
	}
	return slices.Compare(after[:], before[:]) > 0, nil
}

func pulsoVersionParts(version string) ([3]uint64, error) {
	var parts [3]uint64
	n, _ := fmt.Sscanf(version, "v%d.%d.%d", &parts[0], &parts[1], &parts[2])
	if n != len(parts) || fmt.Sprintf("v%d.%d.%d", parts[0], parts[1], parts[2]) != version {
		return parts, errors.New("expected a stable Pulso release version")
	}
	return parts, nil
}

func pulsoExecutableName() string {
	if runtime.GOOS == "windows" {
		return "pulso.exe"
	}
	return "pulso"
}

func runUpdateGo(ctx context.Context, binDir string, args ...string) (string, error) {
	goPath, err := exec.LookPath("go")
	if err != nil {
		return "", errGoUnavailable
	}
	cmd := exec.CommandContext(ctx, goPath, args...)
	cmd.Dir = os.TempDir()
	cmd.Env = append(cmd.Environ(), "GO111MODULE=on", "GOWORK=off", "GOFLAGS=", "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
	if binDir != "" {
		cmd.Env = append(cmd.Env, "GOBIN="+binDir)
	}
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return string(output), err
}
