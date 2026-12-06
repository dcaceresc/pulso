package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/dcaceresc/pulso/internal/config"
	"github.com/dcaceresc/pulso/internal/secret"
	"github.com/dcaceresc/pulso/internal/soloist"
	"github.com/dcaceresc/pulso/internal/spotify"
)

const (
	soloistExitTimeout = 5 * time.Second
	soloistExitPause   = 50 * time.Millisecond
	// removeRetryTimeout y removeRetryPause acotan el reintento del borrado
	// cuando Windows todavía retiene el archivo (sharing violation o access
	// denied) justo después de cerrar Soloist.
	removeRetryTimeout = 2 * time.Second
	removeRetryPause   = 50 * time.Millisecond
	// uninstallWord es la confirmación escrita que exige el comando. Un Enter
	// vacío nunca borra nada.
	uninstallWord   = "uninstall"
	pulsoBinaryKind = "Pulso binary"
	// cancelledUninstall es el único cierre que comparten todas las negativas.
	cancelledUninstall = "Cancelled; nothing was deleted.\n"
	// unlockHint acompaña al error Failed cuando el objetivo sigue bloqueado por
	// otro proceso y el reintento no lo liberó.
	unlockHint = "Close any running Soloist and run pulso uninstall again."
)

var (
	errSoloistCacheDir = errors.New("Could not locate Soloist's default cache directory. Run pulso uninstall again.")
	errHomeDirectory   = errors.New("Could not locate your home directory.")
	errWorkingDir      = errors.New("Could not locate the current working directory.")
	errDaemonPID       = errors.New("Could not identify the running Soloist process. Close it and run pulso uninstall again.")
)

// uninstallTarget es una ruta que la desinstalación informa y, si procede, borra.
type uninstallTarget struct {
	path string
	kind string
}

// uninstallCredential es una credencial del almacén que la desinstalación borra.
// No es una ruta, así que no pasa por guardUninstallTarget.
type uninstallCredential struct {
	label string // texto identificador que se muestra en la salida
	name  string // nombre conocido en internal/secret
	kind  string // tipo legible
}

// uninstallPlan reúne los objetivos resueltos y el directorio de datos que el
// inspector de procesos necesita para saber si Soloist está corriendo.
type uninstallPlan struct {
	dataDir     string
	targets     []uninstallTarget
	credentials []uninstallCredential
}

// uninstallDeps inyecta todo lo que toca el sistema: resolución de rutas,
// inspección de procesos, terminación y borrado.
type uninstallDeps struct {
	plan             func() (uninstallPlan, error)
	executable       func() (string, error)
	removeExecutable func(string) error
	cwd              func() (string, error)
	home             func() (string, error)
	running          func(context.Context, string) (int, bool, error)
	image            func(int) string
	terminate        func(int) error
	alive            func(int) bool
	remove           func(string) error
	// soloistProcesses enumera los procesos cuya imagen es el binario de Soloist
	// gestionado. En Windows usa Toolhelp; en otros sistemas devuelve solo el PID
	// del marcador. Las pruebas lo sustituyen por un fake determinista.
	soloistProcesses func(ctx context.Context, dataDir string) ([]int, error)
	// loadCredential y deleteCredential operan sobre el almacén de credenciales
	// por nombre, no sobre rutas; las pruebas los sustituyen para no tocar el real.
	loadCredential   func(name string) string
	deleteCredential func(name string) error
	exitTimeout      time.Duration
	exitPause        time.Duration
	// removeTimeout y removePause acotan el reintento de borrado ante bloqueos
	// de Windows; las pruebas los reducen para no esperar de verdad.
	removeTimeout time.Duration
	removePause   time.Duration
}

func newUninstallDeps() uninstallDeps {
	return uninstallDeps{
		plan:             func() (uninstallPlan, error) { return uninstallPlanFor(runtime.GOOS, os.Getenv) },
		executable:       os.Executable,
		removeExecutable: removePulsoExecutable,
		cwd:              os.Getwd,
		home:             os.UserHomeDir,
		running:          soloist.Running,
		image:            soloistProcessImage,
		terminate:        terminateSoloistProcess,
		alive:            soloistProcessAlive,
		remove:           os.RemoveAll,
		soloistProcesses: listSoloistProcesses,
		loadCredential:   secret.Load,
		deleteCredential: secret.Delete,
		exitTimeout:      soloistExitTimeout,
		exitPause:        soloistExitPause,
		removeTimeout:    removeRetryTimeout,
		removePause:      removeRetryPause,
	}
}

// uninstallPlanFor compone los objetivos desde los ayudantes que ya usan el
// resto de Pulso; nunca escribe una ruta de usuario a mano.
func uninstallPlanFor(goos string, getenv func(string) string) (uninstallPlan, error) {
	binary, err := managedSoloistPath()
	if err != nil {
		return uninstallPlan{}, err
	}
	clientID, err := spotify.ClientIDPath()
	if err != nil {
		return uninstallPlan{}, err
	}
	session, err := spotify.SessionPath()
	if err != nil {
		return uninstallPlan{}, err
	}
	preferences, err := config.PreferencesPath()
	if err != nil {
		return uninstallPlan{}, err
	}
	dataDir, err := soloistDataDir(goos, getenv)
	if err != nil {
		return uninstallPlan{}, err
	}
	cacheDir, err := soloistCacheDir(goos, getenv)
	if err != nil {
		return uninstallPlan{}, err
	}
	return uninstallPlan{
		dataDir: dataDir,
		targets: []uninstallTarget{
			{path: binary, kind: "managed Soloist binary"},
			{path: clientID, kind: "Spotify Client ID"},
			{path: session, kind: "saved Spotify session"},
			{path: preferences, kind: "Pulso preferences"},
			{path: dataDir, kind: "Soloist data directory (pairing and cache)"},
			{path: cacheDir, kind: "Soloist cache directory"},
		},
		credentials: []uninstallCredential{
			{label: "credential:pulso:soloist-key", name: secret.NameSoloistKey, kind: "Soloist key"},
			{label: "credential:pulso:spotify-client-id", name: secret.NameSpotifyClientID, kind: "Spotify Client ID"},
		},
	}, nil
}

// soloistCacheDir replica la convención de soloistDataDir para la caché del
// daemon. Una plataforma sin directorio de caché conocido no propone ninguno.
func soloistCacheDir(goos string, getenv func(string) string) (string, error) {
	var dir string
	switch goos {
	case "windows":
		if base := getenv("LOCALAPPDATA"); filepath.IsAbs(base) {
			dir = filepath.Join(base, "soloist", "cache")
		}
	case "linux":
		switch {
		case getenv("XDG_CACHE_HOME") != "":
			dir = filepath.Join(getenv("XDG_CACHE_HOME"), "soloist")
		case getenv("HOME") != "":
			dir = filepath.Join(getenv("HOME"), ".cache", "soloist")
		}
	}
	if !filepath.IsAbs(dir) {
		return "", errSoloistCacheDir
	}
	return dir, nil
}

// runUninstall informa el plan, pide la confirmación escrita, cierra un daemon
// en ejecución solo con permiso explícito y borra objetivo por objetivo.
func runUninstall(stdin io.Reader, stdout, stderr io.Writer, deps uninstallDeps) int {
	plan, err := deps.plan()
	if err != nil {
		fmt.Fprintf(stderr, "Could not resolve the Pulso files to delete: %v\nNothing was deleted.\n", err)
		return 1
	}
	home, cwd, err := uninstallRoots(deps)
	if err != nil {
		fmt.Fprintf(stderr, "%v\nNothing was deleted.\n", err)
		return 1
	}
	// Las guardas se evalúan antes de cualquier borrado: un solo objetivo
	// inseguro cancela el plan completo.
	for _, target := range plan.targets {
		if err := guardUninstallTarget(target.path, home, cwd); err != nil {
			fmt.Fprintf(stderr, "Refusing to delete %s: %v\nNothing was deleted.\n", target.path, err)
			return 1
		}
	}

	executable, err := deps.executable()
	if err != nil || !filepath.IsAbs(executable) {
		fmt.Fprintln(stderr, "Could not locate the running Pulso binary.\nNothing was deleted.")
		return 1
	}
	binary := uninstallTarget{path: filepath.Clean(executable), kind: pulsoBinaryKind}
	binaryInfo, err := os.Lstat(binary.path)
	if err == nil && !binaryInfo.Mode().IsRegular() {
		err = errors.New("the path is not a regular file")
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(stderr, "Refusing to delete %s: %v\nNothing was deleted.\n", binary.path, err)
		return 1
	}

	fmt.Fprintln(stdout, "Pulso will delete:")
	for _, target := range plan.targets {
		fmt.Fprintf(stdout, "  %s  %s\n", target.path, target.kind)
	}
	for _, credential := range plan.credentials {
		fmt.Fprintf(stdout, "  %s  %s\n", credential.label, credential.kind)
	}
	fmt.Fprintf(stdout, "  %s  %s\n", binary.path, binary.kind)

	reader := bufio.NewReader(stdin)
	fmt.Fprintf(stdout, "Type %s to continue: ", uninstallWord)
	if !readLine(reader, uninstallWord) {
		fmt.Fprint(stdout, cancelledUninstall)
		return 1
	}

	markerPID, running, err := deps.running(context.Background(), plan.dataDir)
	if err != nil {
		fmt.Fprintf(stderr, "Could not check whether Soloist is running: %v\nNothing was deleted.\n", err)
		return 1
	}
	processes, err := deps.soloistProcesses(context.Background(), plan.dataDir)
	if err != nil {
		fmt.Fprintf(stderr, "Could not check whether Soloist is running: %v\nNothing was deleted.\n", err)
		return 1
	}
	if running || len(processes) > 0 {
		fmt.Fprintln(stdout, "Soloist is running.")
		fmt.Fprint(stdout, "Close it and continue? [y/N] ")
		answer, _ := reader.ReadString('\n')
		switch strings.TrimSpace(answer) {
		case "y", "Y":
		default:
			fmt.Fprint(stdout, cancelledUninstall)
			return 1
		}
		// Un marcador de PID puede nombrar cualquier proceso: solo se termina
		// cuando su imagen es Soloist, y sin comprobar su vida en caso contrario.
		toStop := make([]int, 0, 1+len(processes))
		seen := make(map[int]bool)
		if running {
			if markerPID <= 0 {
				fmt.Fprintf(stderr, "%v\nNothing was deleted.\n", errDaemonPID)
				return 1
			}
			if image := deps.image(markerPID); !isSoloistImage(image) {
				fmt.Fprintf(stderr, "Refusing to stop process %d: its image is %s, not Soloist.\nNothing was deleted.\n", markerPID, describeProcessImage(image))
				return 1
			}
			seen[markerPID] = true
			toStop = append(toStop, markerPID)
		}
		// La enumeración trae todas las instancias de Soloist; una imagen ajena
		// (por ejemplo un PID reutilizado) nunca se termina y se omite.
		for _, pid := range processes {
			if seen[pid] || pid <= 0 {
				continue
			}
			if image := deps.image(pid); !isSoloistImage(image) {
				continue
			}
			seen[pid] = true
			toStop = append(toStop, pid)
		}
		for _, pid := range toStop {
			if err := deps.terminate(pid); err != nil {
				fmt.Fprintf(stderr, "Could not stop Soloist: %v\nNothing was deleted.\n", err)
				return 1
			}
		}
		if !waitForSoloistProcesses(deps.alive, toStop, deps.exitTimeout, deps.exitPause) {
			fmt.Fprintf(stderr, "Soloist did not exit.\nNothing was deleted.\n")
			return 1
		}
	}

	complete := true
	for _, target := range plan.targets {
		switch err := removeUninstallTarget(deps.remove, target.path, deps.removeTimeout, deps.removePause); {
		case os.IsNotExist(err):
			fmt.Fprintf(stdout, "Absent  %s  %s\n", target.path, target.kind)
		case err != nil:
			if isUninstallLockError(err) {
				fmt.Fprintf(stdout, "Failed  %s  %s: %v. %s\n", target.path, target.kind, strings.TrimRight(err.Error(), "."), unlockHint)
			} else {
				fmt.Fprintf(stdout, "Failed  %s  %s: %v\n", target.path, target.kind, err)
			}
			complete = false
		default:
			fmt.Fprintf(stdout, "Removed %s  %s\n", target.path, target.kind)
		}
	}
	// Las credenciales no son rutas y no pasan por guardUninstallTarget; solo se
	// borran los dos nombres conocidos que el plan trae resueltos.
	for _, credential := range plan.credentials {
		if deps.loadCredential(credential.name) == "" {
			fmt.Fprintf(stdout, "Absent  %s  %s\n", credential.label, credential.kind)
			continue
		}
		if err := deps.deleteCredential(credential.name); err != nil {
			fmt.Fprintf(stdout, "Failed  %s  %s: %v\n", credential.label, credential.kind, err)
			complete = false
			continue
		}
		fmt.Fprintf(stdout, "Removed %s  %s\n", credential.label, credential.kind)
	}
	// Conserva el ejecutable si hubo un fallo para poder repetir la limpieza.
	if !complete {
		fmt.Fprintf(stdout, "Kept   %s  %s (run uninstall again after fixing the errors)\n", binary.path, binary.kind)
		return 1
	}
	switch err := removeUninstallExecutable(deps.removeExecutable, binary.path, binaryInfo); {
	case errors.Is(err, os.ErrNotExist):
		fmt.Fprintf(stdout, "Absent  %s  %s\n", binary.path, binary.kind)
	case err != nil:
		fmt.Fprintf(stdout, "Failed  %s  %s: %v\n", binary.path, binary.kind, err)
		return 1
	default:
		fmt.Fprintf(stdout, "Removed %s  %s\n", binary.path, binary.kind)
	}
	return 0
}

// uninstallRoots resuelve el hogar y el directorio actual, que las guardas
// comparan contra cada objetivo.
func uninstallRoots(deps uninstallDeps) (string, string, error) {
	home, err := deps.home()
	if err != nil {
		return "", "", fmt.Errorf("%w: %v", errHomeDirectory, err)
	}
	cwd, err := deps.cwd()
	if err != nil {
		return "", "", fmt.Errorf("%w: %v", errWorkingDir, err)
	}
	return filepath.Clean(home), filepath.Clean(cwd), nil
}

// readLine acepta solo la palabra escrita completa. Cualquier otra respuesta,
// incluido un Enter vacío, no confirma nada.
func readLine(reader *bufio.Reader, want string) bool {
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line) == want
}

// isSoloistImage informa si el nombre de imagen corresponde a Soloist, sin
// distinguir mayúsculas ni la extensión .exe. Un nombre desconocido nunca lo
// es, así que la terminación no procede.
func isSoloistImage(image string) bool {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(image)), ".exe") == "soloist"
}

// describeProcessImage nombra la imagen para el mensaje de aborto.
func describeProcessImage(image string) string {
	if strings.TrimSpace(image) == "" {
		return "unknown"
	}
	return strconv.Quote(image)
}

// guardUninstallTarget rechaza rutas que nunca se deben borrar: vacías, la raíz
// del sistema, el hogar, el directorio actual o cualquier ruta que no pertenezca
// a la carpeta `pulso` o `soloist` que el programa ya conoce.
func guardUninstallTarget(path, home, cwd string) error {
	if strings.TrimSpace(path) == "" || !filepath.IsAbs(path) {
		return errors.New("the path is empty or not absolute")
	}
	clean := filepath.Clean(path)
	if home != "" {
		home = filepath.Clean(home)
	}
	if cwd != "" {
		cwd = filepath.Clean(cwd)
	}
	if clean == string(filepath.Separator) || clean == filepath.VolumeName(clean)+string(filepath.Separator) {
		return errors.New("the path is the filesystem root")
	}
	if home != "" && strings.EqualFold(clean, home) {
		return errors.New("the path is your home directory")
	}
	if cwd != "" && containsPath(clean, cwd) {
		return errors.New("the path contains the current working directory")
	}
	base := strings.TrimSuffix(strings.ToLower(filepath.Base(clean)), ".exe")
	parent := strings.ToLower(filepath.Base(filepath.Dir(clean)))
	// Un objetivo válido es la carpeta pulso/soloist, una de sus entradas
	// directas o el binario gestionado dentro de `pulso/bin`.
	if base != "pulso" && base != "soloist" && parent != "pulso" && parent != "soloist" {
		return fmt.Errorf("the path %q is not named pulso or soloist", filepath.Base(clean))
	}
	return nil
}

// containsPath informa si root es cwd o un ancestro suyo.
func containsPath(root, cwd string) bool {
	root, cwd = strings.ToLower(root), strings.ToLower(cwd)
	if root == cwd {
		return true
	}
	return strings.HasPrefix(cwd, root+string(filepath.Separator))
}

// removeUninstallTarget borra la ruta sin seguir enlaces simbólicos: un enlace
// se elimina como enlace y su destino queda intacto. Cuando el borrado falla por
// un bloqueo de Windows (otro proceso retiene el archivo) reintenta un tiempo
// acotado y da el objetivo por borrado si desaparece por sí solo.
func removeUninstallTarget(remove func(string) error, path string, timeout, pause time.Duration) error {
	if _, err := os.Lstat(path); err != nil {
		return err
	}
	err := remove(path)
	if err == nil {
		return nil
	}
	if !isUninstallLockError(err) {
		return err
	}
	// Un archivo de solo lectura también se ve como acceso denegado al borrarlo:
	// se limpia el atributo antes de reintentar.
	_ = clearReadOnlyAttribute(path)
	deadline := time.Now().Add(timeout)
	for {
		if _, statErr := os.Lstat(path); os.IsNotExist(statErr) {
			return nil
		}
		if !time.Now().Before(deadline) {
			return err
		}
		time.Sleep(pause)
		err = remove(path)
		if err == nil {
			return nil
		}
		if !isUninstallLockError(err) {
			return err
		}
	}
}

// isUninstallLockError informa si err corresponde a un archivo bloqueado en
// Windows: sharing violation o access denied. Fuera de Windows no hay reintento.
func isUninstallLockError(err error) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	return errors.Is(err, syscall.Errno(5)) || errors.Is(err, syscall.Errno(32))
}

// waitForSoloistProcesses espera a que ninguno de los procesos siga vivo. Nunca
// fuerza la salida: si alguno sigue vivo al agotarse la espera, el llamador aborta.
func waitForSoloistProcesses(alive func(int) bool, pids []int, timeout, pause time.Duration) bool {
	if len(pids) == 0 {
		return true
	}
	deadline := time.Now().Add(timeout)
	for {
		anyAlive := false
		for _, pid := range pids {
			if alive(pid) {
				anyAlive = true
				break
			}
		}
		if !anyAlive {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(pause)
	}
}

// removeUninstallExecutable comprueba que la ruta sigue apuntando al archivo
// mostrado al usuario antes de borrar únicamente esa entrada.
func removeUninstallExecutable(remove func(string) error, path string, confirmed os.FileInfo) error {
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if confirmed == nil || !current.Mode().IsRegular() || !os.SameFile(confirmed, current) {
		return errors.New("the executable path changed during uninstall")
	}
	return remove(path)
}
