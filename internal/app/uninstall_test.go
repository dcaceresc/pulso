package app

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/dcaceresc/pulso/internal/config"
	"github.com/dcaceresc/pulso/internal/secret"
	"github.com/dcaceresc/pulso/internal/spotify"
)

type uninstallCase struct {
	root                string
	plan                uninstallPlan
	paths               []string
	config, data, cache string
}

func newUninstallCase(t *testing.T) uninstallCase {
	t.Helper()
	root := t.TempDir()
	configDir := filepath.Join(root, "config", "pulso")
	dataDir := filepath.Join(root, "data", "soloist")
	cacheDir := filepath.Join(root, "cache", "soloist")
	targets := uninstallTargetsFor(configDir, dataDir, cacheDir)
	paths := make([]string, 0, len(targets))
	for _, target := range targets {
		paths = append(paths, target.path)
	}
	return uninstallCase{
		root:   root,
		plan:   uninstallPlan{dataDir: dataDir, targets: targets},
		paths:  paths,
		config: configDir,
		data:   dataDir,
		cache:  cacheDir,
	}
}

func uninstallTargetsFor(configDir, dataDir, cacheDir string) []uninstallTarget {
	return []uninstallTarget{
		{path: filepath.Join(configDir, "bin", "soloist"), kind: "managed Soloist binary"},
		{path: filepath.Join(configDir, "client-id"), kind: "Spotify Client ID"},
		{path: filepath.Join(configDir, "spotify-session.json"), kind: "saved Spotify session"},
		{path: filepath.Join(configDir, "preferences.json"), kind: "Pulso preferences"},
		{path: dataDir, kind: "Soloist data directory (pairing and cache)"},
		{path: cacheDir, kind: "Soloist cache directory"},
	}
}

func (c uninstallCase) create(t *testing.T) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(c.config, "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, path := range c.paths[:4] {
		if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{c.data, c.cache} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "state"), []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	binary := c.binaryPath()
	if err := os.MkdirAll(filepath.Dir(binary), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
}

func (c uninstallCase) binaryPath() string {
	return filepath.Join(c.root, "gopath", "bin", "pulso")
}

func (c uninstallCase) deps() uninstallDeps {
	return uninstallDeps{
		plan:             func() (uninstallPlan, error) { return c.plan, nil },
		executable:       func() (string, error) { return c.binaryPath(), nil },
		removeExecutable: os.Remove,
		cwd:              func() (string, error) { return filepath.Join(c.root, "work", "repo"), nil },
		home:             func() (string, error) { return c.root, nil },
		running:          func(context.Context, string) (int, bool, error) { return 0, false, nil },
		image:            func(int) string { return "soloist" },
		terminate:        func(int) error { return nil },
		alive:            func(int) bool { return false },
		remove:           os.RemoveAll,
		soloistProcesses: func(context.Context, string) ([]int, error) { return nil, nil },
		loadCredential:   func(string) string { return "" },
		deleteCredential: func(string) error { return nil },
		exitTimeout:      10 * time.Millisecond,
		exitPause:        time.Millisecond,
		removeTimeout:    10 * time.Millisecond,
		removePause:      time.Millisecond,
	}
}

func runUninstallFixture(t *testing.T, deps uninstallDeps, input string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := runUninstall(strings.NewReader(input), &stdout, &stderr, deps)
	return code, stdout.String(), stderr.String()
}

func assertPresent(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if _, err := os.Lstat(path); err != nil {
			t.Fatalf("%s should still exist: %v", path, err)
		}
	}
}

func assertGone(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("%s should be gone, stat error = %v", path, err)
		}
	}
}

func TestUninstallPrintsPlanAndRequiresTypedWord(t *testing.T) {
	for _, input := range []string{"\n", "", "delete\n", "UNINSTALL\n", "uninstall please\n"} {
		t.Run(strings.TrimSpace(input), func(t *testing.T) {
			fixture := newUninstallCase(t)
			fixture.create(t)
			code, stdout, stderr := runUninstallFixture(t, fixture.deps(), input)
			if code != 1 {
				t.Fatalf("exit = %d, want 1", code)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
			if !strings.Contains(stdout, "Pulso will delete:") || !strings.Contains(stdout, "Type uninstall to continue: ") {
				t.Fatalf("stdout = %q", stdout)
			}
			for _, target := range fixture.plan.targets {
				if !strings.Contains(stdout, target.path+"  "+target.kind) {
					t.Fatalf("stdout = %q, missing %q", stdout, target.path+"  "+target.kind)
				}
			}
			if !strings.Contains(stdout, "Cancelled; nothing was deleted.") {
				t.Fatalf("stdout = %q", stdout)
			}
			if !strings.Contains(stdout, fixture.binaryPath()+"  "+pulsoBinaryKind) {
				t.Fatalf("the executable was not listed before confirmation: %q", stdout)
			}
			assertPresent(t, fixture.paths...)
			assertPresent(t, fixture.binaryPath())
		})
	}
}

func TestUninstallRemovesEveryTarget(t *testing.T) {
	fixture := newUninstallCase(t)
	fixture.create(t)
	code, stdout, stderr := runUninstallFixture(t, fixture.deps(), "uninstall\n")
	if code != 0 || stderr != "" {
		t.Fatalf("exit = %d, stderr = %q, stdout = %q", code, stderr, stdout)
	}
	assertGone(t, fixture.paths...)
	for _, target := range fixture.plan.targets {
		if !strings.Contains(stdout, "Removed "+target.path+"  "+target.kind) {
			t.Fatalf("stdout = %q, missing removal of %q", stdout, target.path)
		}
	}
	assertGone(t, fixture.binaryPath())
	if !strings.Contains(stdout, "Removed "+fixture.binaryPath()+"  "+pulsoBinaryKind) {
		t.Fatalf("stdout = %q, want removal of the Pulso binary", stdout)
	}
}

func TestUninstallRemovesRunningExecutable(t *testing.T) {
	const childBinary = "pulso-uninstall-fixture"
	const childPathEnv = "PULSO_TEST_UNINSTALL_EXECUTABLE"
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	name := childBinary
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if expected := os.Getenv(childPathEnv); expected != "" {
		if !strings.EqualFold(self, expected) || filepath.Base(self) != name {
			t.Fatal("the executable is not the disposable test copy")
		}
		if err := removePulsoExecutable(self); err != nil {
			t.Fatal(err)
		}
		assertGone(t, self)
		return
	}
	program, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, program, 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-test.run=^TestUninstallRemovesRunningExecutable$")
	cmd.Env = append(os.Environ(), childPathEnv+"="+path)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("self-removal failed: %v\n%s", err, output)
	}
	assertGone(t, path)
}

func TestUninstallKeepsAReplacementExecutable(t *testing.T) {
	fixture := newUninstallCase(t)
	fixture.create(t)
	path := fixture.binaryPath()
	deps := fixture.deps()
	deps.running = func(context.Context, string) (int, bool, error) {
		if err := os.Rename(path, path+".original"); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("replacement"), 0o700); err != nil {
			t.Fatal(err)
		}
		return 0, false, nil
	}
	code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\n")
	if code != 1 || stderr != "" || !strings.Contains(stdout, "executable path changed") {
		t.Fatalf("exit = %d, stderr = %q, stdout = %q", code, stderr, stdout)
	}
	assertPresent(t, path)
}

func TestUninstallReportsAbsentTargetsAndIsIdempotent(t *testing.T) {
	fixture := newUninstallCase(t)
	deps := fixture.deps()
	for run := 1; run <= 2; run++ {
		code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\n")
		if code != 0 || stderr != "" {
			t.Fatalf("run %d: exit = %d, stderr = %q, stdout = %q", run, code, stderr, stdout)
		}
		for _, target := range fixture.plan.targets {
			if !strings.Contains(stdout, "Absent  "+target.path+"  "+target.kind) {
				t.Fatalf("run %d: stdout = %q, missing absent %q", run, stdout, target.path)
			}
		}
		assertGone(t, fixture.paths...)
	}
}

func TestUninstallDeclinedDaemonQuestionDeletesNothing(t *testing.T) {
	for _, answer := range []string{"\n", "n\n", "no\n", "Y E S\n"} {
		t.Run(strings.TrimSpace(answer), func(t *testing.T) {
			fixture := newUninstallCase(t)
			fixture.create(t)
			deps := fixture.deps()
			terminated := 0
			deps.running = func(context.Context, string) (int, bool, error) { return 4242, true, nil }
			deps.terminate = func(int) error { terminated++; return nil }
			code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\n"+answer)
			if code != 1 || stderr != "" {
				t.Fatalf("exit = %d, stderr = %q, stdout = %q", code, stderr, stdout)
			}
			if !strings.Contains(stdout, "Soloist is running.") || !strings.Contains(stdout, "Close it and continue? [y/N] ") {
				t.Fatalf("stdout = %q", stdout)
			}
			if !strings.Contains(stdout, "Cancelled; nothing was deleted.") {
				t.Fatalf("stdout = %q", stdout)
			}
			if terminated != 0 {
				t.Fatalf("terminator called %d times", terminated)
			}
			assertPresent(t, fixture.paths...)
		})
	}
}

// Un marcador de PID solo se termina cuando la imagen es Soloist; cualquier
// otra imagen, incluida la desconocida, aborta sin señalar ni borrar nada.
func TestUninstallRefusesToStopUnverifiedProcess(t *testing.T) {
	for _, image := range []string{"bash", "unknown", "", "soloist-helper"} {
		t.Run(image, func(t *testing.T) {
			fixture := newUninstallCase(t)
			fixture.create(t)
			deps := fixture.deps()
			terminated, checked := 0, 0
			deps.running = func(context.Context, string) (int, bool, error) { return 4242, true, nil }
			deps.image = func(int) string { return image }
			deps.terminate = func(int) error { terminated++; return nil }
			deps.alive = func(int) bool { checked++; return true }
			code, _, stderr := runUninstallFixture(t, deps, "uninstall\ny\n")
			if code != 1 {
				t.Fatalf("exit = %d, want 1", code)
			}
			if terminated != 0 || checked != 0 {
				t.Fatalf("terminate calls = %d, liveness checks = %d; want 0 and 0", terminated, checked)
			}
			if !strings.Contains(stderr, "4242") || !strings.Contains(stderr, "Nothing was deleted.") {
				t.Fatalf("stderr = %q, want the pid and nothing deleted", stderr)
			}
			assertPresent(t, fixture.paths...)
		})
	}
}

// El nombre de la imagen se compara sin mayúsculas y sin la extensión .exe.
func TestUninstallStopsVerifiedSoloistImages(t *testing.T) {
	for _, image := range []string{"soloist", "SOLOIST.exe"} {
		t.Run(image, func(t *testing.T) {
			fixture := newUninstallCase(t)
			fixture.create(t)
			deps := fixture.deps()
			stopped, terminated := false, 0
			deps.running = func(context.Context, string) (int, bool, error) { return 4242, true, nil }
			deps.image = func(int) string { return image }
			deps.terminate = func(pid int) error {
				if pid != 4242 {
					t.Fatalf("terminated pid %d, want 4242", pid)
				}
				terminated++
				stopped = true
				return nil
			}
			deps.alive = func(int) bool { return !stopped }
			code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\ny\n")
			if code != 0 || stderr != "" {
				t.Fatalf("exit = %d, stderr = %q, stdout = %q", code, stderr, stdout)
			}
			if terminated != 1 {
				t.Fatalf("terminator called %d times", terminated)
			}
			assertGone(t, fixture.paths...)
		})
	}
}

func TestUninstallStopsRunningDaemonThenDeletes(t *testing.T) {
	fixture := newUninstallCase(t)
	fixture.create(t)
	deps := fixture.deps()
	stopped, terminated := false, 0
	deps.running = func(context.Context, string) (int, bool, error) { return 4242, true, nil }
	deps.terminate = func(pid int) error {
		if pid != 4242 {
			t.Fatalf("terminated pid %d, want 4242", pid)
		}
		terminated++
		stopped = true
		return nil
	}
	deps.alive = func(pid int) bool {
		if pid != 4242 {
			t.Fatalf("checked pid %d, want 4242", pid)
		}
		return !stopped
	}
	code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\ny\n")
	if code != 0 || stderr != "" {
		t.Fatalf("exit = %d, stderr = %q, stdout = %q", code, stderr, stdout)
	}
	if terminated != 1 {
		t.Fatalf("terminator called %d times", terminated)
	}
	assertGone(t, fixture.paths...)
}

func TestUninstallAbortsWhenDaemonIgnoresTermination(t *testing.T) {
	fixture := newUninstallCase(t)
	fixture.create(t)
	deps := fixture.deps()
	terminated := 0
	deps.running = func(context.Context, string) (int, bool, error) { return 4242, true, nil }
	deps.terminate = func(int) error { terminated++; return nil }
	deps.alive = func(int) bool { return true }
	deps.exitTimeout = 2 * time.Millisecond
	code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\ny\n")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if terminated != 1 {
		t.Fatalf("terminator called %d times", terminated)
	}
	if !strings.Contains(stderr, "did not exit") || !strings.Contains(stderr, "Nothing was deleted.") {
		t.Fatalf("stderr = %q, stdout = %q", stderr, stdout)
	}
	assertPresent(t, fixture.paths...)
}

func TestUninstallRefusesUnsafeTargets(t *testing.T) {
	for _, tc := range []struct {
		name   string
		path   func(c uninstallCase) string
		reason string
	}{
		{name: "empty path", path: func(uninstallCase) string { return "" }, reason: "empty or not absolute"},
		{name: "filesystem root", path: func(uninstallCase) string { return string(filepath.Separator) }, reason: "filesystem root"},
		{name: "home directory", path: func(c uninstallCase) string { return c.root }, reason: "home directory"},
		{name: "foreign directory", path: func(c uninstallCase) string { return filepath.Join(c.root, "Descargas") }, reason: "not named pulso or soloist"},
		{name: "working directory", path: func(c uninstallCase) string { return filepath.Join(c.root, "work") }, reason: "current working directory"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newUninstallCase(t)
			fixture.create(t)
			valid := fixture.paths[1]
			deps := fixture.deps()
			deps.plan = func() (uninstallPlan, error) {
				return uninstallPlan{dataDir: fixture.data, targets: []uninstallTarget{
					{path: valid, kind: "Spotify Client ID"},
					{path: tc.path(fixture), kind: "unsafe target"},
				}}, nil
			}
			code, _, stderr := runUninstallFixture(t, deps, "uninstall\n")
			if code != 1 {
				t.Fatalf("exit = %d, want 1", code)
			}
			if !strings.Contains(stderr, "Refusing to delete") || !strings.Contains(stderr, tc.reason) {
				t.Fatalf("stderr = %q, want reason %q", stderr, tc.reason)
			}
			assertPresent(t, valid)
		})
	}
}

// La confirmación escrita se comprueba con los resolutores reales de rutas:
// ninguna respuesta distinta de la palabra exacta borra algo.
func TestUninstallConfirmationGateUsesRealPaths(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "APPDATA", "LOCALAPPDATA", "HOME"} {
		t.Setenv(name, filepath.Join(root, name))
	}
	t.Setenv("STATE_DIRECTORY", "")
	removals := 0
	for _, input := range []string{"", "\n", "yes\n", "UNINSTALL\n", "uninstall please\n", "y\n"} {
		t.Run(strings.TrimSpace(input), func(t *testing.T) {
			removals = 0
			deps := newUninstallDeps()
			deps.home = func() (string, error) { return filepath.Join(root, "HOME"), nil }
			deps.cwd = func() (string, error) { return filepath.Join(root, "work", "repo"), nil }
			deps.running = func(context.Context, string) (int, bool, error) { return 0, false, nil }
			deps.soloistProcesses = func(context.Context, string) ([]int, error) { return nil, nil }
			deps.terminate = func(int) error { return nil }
			deps.alive = func(int) bool { return false }
			deps.remove = func(string) error { removals++; return nil }
			code, stdout, stderr := runUninstallFixture(t, deps, input)
			if code != 1 || stderr != "" || removals != 0 {
				t.Fatalf("exit = %d, removals = %d, stderr = %q, stdout = %q", code, removals, stderr, stdout)
			}
			if !strings.Contains(stdout, "Cancelled; nothing was deleted.") {
				t.Fatalf("stdout = %q", stdout)
			}
		})
	}
}

// Un enlace simbólico se elimina como enlace: su destino queda intacto.
func TestUninstallRemovesSymlinkWithoutFollowingIt(t *testing.T) {
	fixture := newUninstallCase(t)
	if err := os.MkdirAll(filepath.Join(fixture.root, "data"), 0o700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(fixture.root, "outside")
	if err := os.MkdirAll(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(outside, "keep.txt")
	if err := os.WriteFile(keep, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := fixture.data
	if err := os.Symlink(outside, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	deps := fixture.deps()
	deps.plan = func() (uninstallPlan, error) {
		return uninstallPlan{dataDir: link, targets: []uninstallTarget{{path: link, kind: "Soloist data directory"}}}, nil
	}
	code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\n")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "Removed "+link) {
		t.Fatalf("exit = %d, stderr = %q, stdout = %q", code, stderr, stdout)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("symlink still present: %v", err)
	}
	if _, err := os.Lstat(keep); err != nil {
		t.Fatalf("symlink target changed: %v", err)
	}
}

// La guarda normaliza el nombre del objetivo: acepta un separador final y las
// mayúsculas, y rechaza el hogar, un recorrido ascendente, el directorio de
// trabajo y un nombre ajeno.
func TestGuardUninstallTargetNormalisation(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	cwd := filepath.Join(home, "work", "repo")
	for _, tc := range []struct {
		name    string
		path    string
		home    string
		wantErr bool
	}{
		{name: "trailing separator", path: filepath.Join(home, ".config", "pulso") + string(filepath.Separator), home: home},
		{name: "upper-case PULSO", path: filepath.Join(home, ".config", "PULSO"), home: home},
		{name: "home with trailing separator", path: home + string(filepath.Separator), home: home + string(filepath.Separator), wantErr: true},
		{name: "parent traversal", path: filepath.Join(home, ".config", "pulso", "..", ".."), home: home, wantErr: true},
		{name: "working directory ancestor", path: filepath.Join(home, "work"), home: home, wantErr: true},
		{name: "foreign name", path: filepath.Join(root, "Descargas"), home: home, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := guardUninstallTarget(tc.path, tc.home, cwd)
			if tc.wantErr != (err != nil) {
				t.Fatalf("guard(%q) = %v, wantErr = %v", tc.path, err, tc.wantErr)
			}
		})
	}
}

func TestUninstallKeepsGoingAfterAFailedDeletion(t *testing.T) {
	fixture := newUninstallCase(t)
	fixture.create(t)
	deps := fixture.deps()
	failing := fixture.paths[1]
	boom := errors.New("fixture deletion failure")
	deps.remove = func(path string) error {
		if path == failing {
			return boom
		}
		return os.RemoveAll(path)
	}
	code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\n")
	if code != 1 || stderr != "" {
		t.Fatalf("exit = %d, stderr = %q, stdout = %q", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "Failed  "+failing+"  Spotify Client ID: "+boom.Error()) {
		t.Fatalf("stdout = %q", stdout)
	}
	assertPresent(t, failing, fixture.binaryPath())
	for _, path := range fixture.paths[2:] {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("%s was not processed after the failure: %v", path, err)
		}
	}
	if !strings.Contains(stdout, "Removed "+fixture.paths[2]) {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestUninstallPlanUsesExistingHelpers(t *testing.T) {
	root := t.TempDir()
	configDir := filepath.Join(root, "config")
	t.Setenv("XDG_CONFIG_HOME", configDir) // Linux
	t.Setenv("APPDATA", configDir)         // Windows
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	t.Setenv("LOCALAPPDATA", filepath.Join(root, "local"))
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("STATE_DIRECTORY", "")

	plan, err := uninstallPlanFor(runtime.GOOS, os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	binary, err := managedSoloistPath()
	if err != nil {
		t.Fatal(err)
	}
	clientID, err := spotify.ClientIDPath()
	if err != nil {
		t.Fatal(err)
	}
	session, err := spotify.SessionPath()
	if err != nil {
		t.Fatal(err)
	}
	preferences, err := config.PreferencesPath()
	if err != nil {
		t.Fatal(err)
	}
	dataDir, err := soloistDataDir(runtime.GOOS, os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	cacheDir, err := soloistCacheDir(runtime.GOOS, os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	want := []uninstallTarget{
		{path: binary, kind: "managed Soloist binary"},
		{path: clientID, kind: "Spotify Client ID"},
		{path: session, kind: "saved Spotify session"},
		{path: preferences, kind: "Pulso preferences"},
		{path: dataDir, kind: "Soloist data directory (pairing and cache)"},
		{path: cacheDir, kind: "Soloist cache directory"},
	}
	if plan.dataDir != dataDir || !reflect.DeepEqual(plan.targets, want) {
		t.Fatalf("plan = %+v, want data dir %q and targets %+v", plan, dataDir, want)
	}
	wantCredentials := []uninstallCredential{
		{label: "credential:pulso:soloist-key", name: secret.NameSoloistKey, kind: "Soloist key"},
		{label: "credential:pulso:spotify-client-id", name: secret.NameSpotifyClientID, kind: "Spotify Client ID"},
	}
	if !reflect.DeepEqual(plan.credentials, wantCredentials) {
		t.Fatalf("credentials = %+v, want %+v", plan.credentials, wantCredentials)
	}
	for _, target := range plan.targets {
		if !filepath.IsAbs(target.path) {
			t.Fatalf("%q is not absolute", target.path)
		}
		if err := guardUninstallTarget(target.path, filepath.Join(root, "home"), root); err != nil {
			t.Fatalf("the real plan violates the guards at %q: %v", target.path, err)
		}
	}
}

func TestSoloistCacheDir(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{
		"XDG_CACHE_HOME": filepath.Join(root, "xdg-cache"),
		"HOME":           filepath.Join(root, "home"),
		"LOCALAPPDATA":   filepath.Join(root, "local"),
	}
	getenv := func(name string) string { return env[name] }
	for _, tc := range []struct{ platform, unset, want string }{
		{"windows", "", filepath.Join(env["LOCALAPPDATA"], "soloist", "cache")},
		{"linux", "", filepath.Join(env["XDG_CACHE_HOME"], "soloist")},
		{"linux", "XDG_CACHE_HOME", filepath.Join(env["HOME"], ".cache", "soloist")},
	} {
		delete(env, tc.unset)
		if got, err := soloistCacheDir(tc.platform, getenv); err != nil || got != tc.want {
			t.Fatalf("%s cache directory = %q, %v; want %q", tc.platform, got, err, tc.want)
		}
	}
	delete(env, "HOME")
	if got, err := soloistCacheDir("linux", getenv); got != "" || err == nil {
		t.Fatalf("missing default cache directory = %q, %v", got, err)
	}
}

func fixtureCredentials() []uninstallCredential {
	return []uninstallCredential{
		{label: "credential:pulso:soloist-key", name: secret.NameSoloistKey, kind: "Soloist key"},
		{label: "credential:pulso:spotify-client-id", name: secret.NameSpotifyClientID, kind: "Spotify Client ID"},
	}
}

func TestUninstallListsCredentialsBeforeConfirmation(t *testing.T) {
	fixture := newUninstallCase(t)
	fixture.create(t)
	fixture.plan.credentials = fixtureCredentials()
	code, stdout, stderr := runUninstallFixture(t, fixture.deps(), "\n")
	if code != 1 || stderr != "" {
		t.Fatalf("exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	prompt := "Type uninstall to continue: "
	for _, line := range []string{
		"credential:pulso:soloist-key  Soloist key",
		"credential:pulso:spotify-client-id  Spotify Client ID",
	} {
		i, j := strings.Index(stdout, line), strings.Index(stdout, prompt)
		if i < 0 || j < 0 || i > j {
			t.Fatalf("credential %q must be listed before the confirmation prompt:\n%s", line, stdout)
		}
	}
}

func TestUninstallRemovesCredentials(t *testing.T) {
	fixture := newUninstallCase(t)
	fixture.create(t)
	fixture.plan.credentials = fixtureCredentials()
	deleted := map[string]bool{}
	deps := fixture.deps()
	deps.loadCredential = func(string) string { return "fixture" }
	deps.deleteCredential = func(name string) error { deleted[name] = true; return nil }
	code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\n")
	if code != 0 || stderr != "" {
		t.Fatalf("exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	if !deleted[secret.NameSoloistKey] || !deleted[secret.NameSpotifyClientID] {
		t.Fatalf("deleted=%v, want both credentials", deleted)
	}
	for _, line := range []string{
		"Removed credential:pulso:soloist-key  Soloist key",
		"Removed credential:pulso:spotify-client-id  Spotify Client ID",
	} {
		if !strings.Contains(stdout, line) {
			t.Fatalf("stdout=%q, missing %q", stdout, line)
		}
	}
}

func TestUninstallReportsAbsentCredentials(t *testing.T) {
	fixture := newUninstallCase(t)
	fixture.create(t)
	fixture.plan.credentials = fixtureCredentials()
	deleted := 0
	deps := fixture.deps()
	deps.loadCredential = func(string) string { return "" }
	deps.deleteCredential = func(string) error { deleted++; return nil }
	code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\n")
	if code != 0 || stderr != "" {
		t.Fatalf("exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	if deleted != 0 {
		t.Fatalf("deleteCredential called %d times for absent credentials", deleted)
	}
	for _, line := range []string{
		"Absent  credential:pulso:soloist-key  Soloist key",
		"Absent  credential:pulso:spotify-client-id  Spotify Client ID",
	} {
		if !strings.Contains(stdout, line) {
			t.Fatalf("stdout=%q, missing %q", stdout, line)
		}
	}
}

func TestUninstallReportsFailedCredential(t *testing.T) {
	fixture := newUninstallCase(t)
	fixture.create(t)
	fixture.plan.credentials = fixtureCredentials()
	deps := fixture.deps()
	deps.loadCredential = func(string) string { return "fixture" }
	deps.deleteCredential = func(name string) error {
		if name == secret.NameSoloistKey {
			return errors.New("fixture credential failure")
		}
		return nil
	}
	code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\n")
	if code != 1 || stderr != "" {
		t.Fatalf("exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "Failed  credential:pulso:soloist-key  Soloist key: fixture credential failure") {
		t.Fatalf("stdout=%q", stdout)
	}
	if !strings.Contains(stdout, "Removed credential:pulso:spotify-client-id  Spotify Client ID") {
		t.Fatalf("stdout=%q", stdout)
	}
}

func TestUninstallRetriesLockedRemoval(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("el reintento de bloqueo es específico de Windows")
	}
	for _, tc := range []struct {
		name      string
		failures  int // -1 significa siempre bloqueado
		nonLock   bool
		wantExit  int
		wantCalls int
		wantLine  string
	}{
		{"removes after lock failures", 2, false, 0, 3, "Removed "},
		{"always locked fails with hint", -1, false, 1, 0, "Failed  "},
		{"non-lock error is not retried", 0, true, 1, 1, "Failed  "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newUninstallCase(t)
			fixture.create(t)
			path := fixture.paths[1]
			deps := fixture.deps()
			deps.plan = func() (uninstallPlan, error) {
				return uninstallPlan{dataDir: fixture.data, targets: []uninstallTarget{{path: path, kind: "Spotify Client ID"}}}, nil
			}
			calls := 0
			deps.remove = func(string) error {
				calls++
				if tc.nonLock {
					return errors.New("boom")
				}
				if tc.failures == -1 || calls <= tc.failures {
					return syscall.Errno(32)
				}
				return nil
			}
			code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\n")
			if code != tc.wantExit || stderr != "" {
				t.Fatalf("exit=%d stderr=%q stdout=%q", code, stderr, stdout)
			}
			if !strings.Contains(stdout, tc.wantLine+path) {
				t.Fatalf("stdout=%q, want %q", stdout, tc.wantLine+path)
			}
			if tc.wantCalls != 0 && calls != tc.wantCalls {
				t.Fatalf("remove calls=%d, want %d", calls, tc.wantCalls)
			}
			if tc.failures == -1 && !strings.Contains(stdout, unlockHint) {
				t.Fatalf("stdout=%q, want the unlock hint", stdout)
			}
		})
	}
}

func TestUninstallStopsAllEnumeratedSoloistProcesses(t *testing.T) {
	fixture := newUninstallCase(t)
	fixture.create(t)
	deps := fixture.deps()
	deps.running = func(context.Context, string) (int, bool, error) { return 0, false, nil }
	deps.soloistProcesses = func(context.Context, string) ([]int, error) {
		return []int{101, 202, 303}, nil
	}
	deps.image = func(pid int) string {
		switch pid {
		case 101:
			return "soloist"
		case 202:
			return "SOLOIST.EXE"
		default:
			return "bash"
		}
	}
	terminated := map[int]bool{}
	stopped := map[int]bool{}
	deps.terminate = func(pid int) error {
		terminated[pid] = true
		stopped[pid] = true
		return nil
	}
	deps.alive = func(pid int) bool { return !stopped[pid] }
	code, stdout, stderr := runUninstallFixture(t, deps, "uninstall\ny\n")
	if code != 0 || stderr != "" {
		t.Fatalf("exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "Soloist is running.") {
		t.Fatalf("stdout=%q, want the running prompt", stdout)
	}
	if !terminated[101] || !terminated[202] {
		t.Fatalf("terminated=%v, want 101 and 202", terminated)
	}
	if terminated[303] {
		t.Fatalf("terminated the foreign process 303: %v", terminated)
	}
}
