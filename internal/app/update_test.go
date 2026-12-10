package app

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/dcaceresc/pulso/internal/config"
)

func TestRunUpdate(t *testing.T) {
	for _, tt := range []struct {
		name, latest, built, output string
		lookupErr, installErr       error
		wantInstall                 bool
		exit                        int
	}{
		{name: "build and replace", latest: "v0.12.0", built: "v0.12.0", wantInstall: true, output: "Pulso updated from v0.2.1 to v0.12.0."},
		{name: "already current", latest: "v0.2.1", output: "Pulso v0.2.1 is up to date."},
		{name: "no downgrade", latest: "v0.2.0", output: "Pulso v0.2.1 is up to date."},
		{name: "missing Go", lookupErr: errGoUnavailable, exit: 1, output: "Install Go and add it to PATH"},
		{name: "lookup failed", lookupErr: errors.New("proxy unavailable"), exit: 1, output: "look up the latest release"},
		{name: "unexpected version", latest: "v0.3.0-rc.1", exit: 1, output: "expected a stable Pulso release version"},
		{name: "failed build leaves existing binary", latest: "v0.12.0", wantInstall: true, installErr: errors.New("build failed"), exit: 1, output: "build Pulso v0.12.0"},
		{name: "wrong build leaves existing binary", latest: "v0.12.0", built: "v0.2.0", wantInstall: true, exit: 1, output: "the new executable is not an official Pulso v0.12.0 build"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, pulsoExecutableName())
			if err := os.WriteFile(target, []byte("previous"), 0o700); err != nil {
				t.Fatal(err)
			}
			installed := false
			var staging string
			deps := updateDeps{
				executable: func() (string, error) { return target, nil },
				runGo: func(ctx context.Context, binDir string, args ...string) (string, error) {
					if _, ok := ctx.Deadline(); !ok {
						t.Fatal("Go command has no deadline")
					}
					if binDir == "" {
						if !slices.Equal(args, []string{"list", "-m", "-f", "{{.Version}}", pulsoModule + "@latest"}) {
							t.Fatalf("unexpected lookup arguments: %q", args)
						}
						return tt.latest + "\n", tt.lookupErr
					}
					installed, staging = true, binDir
					if filepath.Dir(binDir) != dir || !slices.Equal(args, []string{"install", pulsoPackage + "@" + tt.latest}) {
						t.Fatalf("unexpected installation in %q with arguments %q", binDir, args)
					}
					if err := os.WriteFile(filepath.Join(binDir, pulsoExecutableName()), []byte("new"), 0o700); err != nil {
						t.Fatal(err)
					}
					return "", tt.installErr
				},
				buildInfo: func(path string) (*debug.BuildInfo, error) {
					if path != filepath.Join(staging, pulsoExecutableName()) {
						t.Fatalf("unexpected build info path: %q", path)
					}
					return &debug.BuildInfo{
						Path: pulsoPackage,
						Main: debug.Module{Path: pulsoModule, Version: tt.built},
					}, nil
				},
			}
			var stdout, stderr bytes.Buffer
			exit := runUpdate(&stdout, &stderr, config.Preferences{Language: "en"}, "v0.2.1", deps)
			output, other := stdout.String(), stderr.String()
			if tt.exit != 0 {
				output, other = other, output
			}
			if exit != tt.exit || !strings.Contains(output, tt.output) || other != "" || installed != tt.wantInstall {
				t.Fatalf("exit=%d stdout=%q stderr=%q installed=%t", exit, &stdout, &stderr, installed)
			}
			want := "previous"
			if tt.wantInstall && tt.exit == 0 {
				want = "new"
			}
			got, err := os.ReadFile(target)
			if err != nil || string(got) != want {
				t.Fatalf("target=%q error=%v, want %q", got, err, want)
			}
			if staging != "" {
				if _, err := os.Stat(staging); !os.IsNotExist(err) {
					t.Fatalf("staging directory was not removed: %v", err)
				}
			}
		})
	}
}
