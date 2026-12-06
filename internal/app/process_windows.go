//go:build windows

package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// stillActive es el código que Windows informa para un proceso vivo.
const stillActive = 259

const (
	// th32csSnapProcess corresponde a TH32CS_SNAPPROCESS.
	th32csSnapProcess = 0x2
	// fileAttributeReadonly corresponde a FILE_ATTRIBUTE_READONLY.
	fileAttributeReadonly = 0x1
	// invalidFileAttributes es el valor de error de GetFileAttributesW.
	invalidFileAttributes = 0xFFFFFFFF
)

var (
	kernel32DLL                    = syscall.NewLazyDLL("kernel32.dll")
	procQueryFullProcessImageNameW = kernel32DLL.NewProc("QueryFullProcessImageNameW")
	procCreateToolhelp32Snapshot   = kernel32DLL.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW            = kernel32DLL.NewProc("Process32FirstW")
	procProcess32NextW             = kernel32DLL.NewProc("Process32NextW")
	procGetFileAttributesW         = kernel32DLL.NewProc("GetFileAttributesW")
	procSetFileAttributesW         = kernel32DLL.NewProc("SetFileAttributesW")
)

// queryFullProcessImageName obtiene la ruta del ejecutable del handle abierto.
func queryFullProcessImageName(handle syscall.Handle, buffer *uint16, size *uint32) error {
	r1, _, callErr := procQueryFullProcessImageNameW.Call(uintptr(handle), 0, uintptr(unsafe.Pointer(buffer)), uintptr(unsafe.Pointer(size)))
	if r1 != 0 {
		return nil
	}
	if code, ok := callErr.(syscall.Errno); ok && code != 0 {
		return callErr
	}
	return syscall.EINVAL
}

// removePulsoExecutable retira la entrada del ejecutable al cerrar el handle,
// aunque Windows aún mantenga cargada la imagen del proceso.
func removePulsoExecutable(path string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(name, windows.DELETE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	flags := uint32(windows.FILE_DISPOSITION_DELETE | windows.FILE_DISPOSITION_POSIX_SEMANTICS)
	err = windows.SetFileInformationByHandle(handle, windows.FileDispositionInfoEx,
		(*byte)(unsafe.Pointer(&flags)), uint32(unsafe.Sizeof(flags)))
	closeErr := windows.CloseHandle(handle)
	return errors.Join(err, closeErr)
}

// terminateSoloistProcess usa TerminateProcess, la terminación que ofrece la
// plataforma; Windows no tiene SIGTERM.
func terminateSoloistProcess(pid int) error {
	if pid <= 0 {
		return errors.New("invalid Soloist process identifier")
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return process.Kill()
}

// soloistProcessAlive consulta el proceso sin terminarlo y sin exigir permisos
// de escritura.
func soloistProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	handle, err := syscall.OpenProcess(syscall.PROCESS_QUERY_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(handle)
	var code uint32
	if err := syscall.GetExitCodeProcess(handle, &code); err != nil {
		return false
	}
	return code == stillActive
}

// soloistProcessImage devuelve el nombre base del ejecutable del PID mediante
// QueryFullProcessImageNameW sobre el handle que ya se abre. Cualquier fallo
// significa "desconocido".
func soloistProcessImage(pid int) string {
	if pid <= 0 {
		return ""
	}
	handle, err := syscall.OpenProcess(syscall.PROCESS_QUERY_INFORMATION, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(handle)
	buffer := make([]uint16, 1024)
	size := uint32(len(buffer))
	if err := queryFullProcessImageName(handle, &buffer[0], &size); err != nil {
		return ""
	}
	return filepath.Base(syscall.UTF16ToString(buffer[:size]))
}

// processEntry32W replica PROCESSENTRY32W de tlhelp32.h, que Process32FirstW y
// Process32NextW rellenan.
type processEntry32W struct {
	size              uint32
	usage             uint32
	processID         uint32
	defaultHeapID     uintptr
	moduleID          uint32
	threads           uint32
	parentProcessID   uint32
	priorityClassBase int32
	flags             uint32
	exeFile           [260]uint16
}

// listSoloistProcesses enumera los procesos cuya imagen es el binario de Soloist
// gestionado, comparando la ruta resuelta sin distinguir mayúsculas.
func listSoloistProcesses(ctx context.Context, dataDir string) ([]int, error) {
	_ = dataDir
	binary, err := managedSoloistPath()
	if err != nil {
		return nil, err
	}
	return soloistProcessesByPath(ctx, binary)
}

// soloistProcessesByPath recorre la snapshot de procesos y devuelve los PID cuya
// imagen coincide con binary. La comparación se hace con la ruta resuelta.
func soloistProcessesByPath(ctx context.Context, binary string) ([]int, error) {
	binary = normalizeImagePath(binary)
	snapshot, _, callErr := procCreateToolhelp32Snapshot.Call(th32csSnapProcess, 0)
	if snapshot == 0 || snapshot == ^uintptr(0) {
		if errno, ok := callErr.(syscall.Errno); ok && errno != 0 {
			return nil, errno
		}
		return nil, syscall.EINVAL
	}
	defer syscall.CloseHandle(syscall.Handle(snapshot))

	var entry processEntry32W
	entry.size = uint32(unsafe.Sizeof(entry))
	var pids []int
	r, _, _ := procProcess32FirstW.Call(snapshot, uintptr(unsafe.Pointer(&entry)))
	for r != 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if pid := int(entry.processID); pid > 0 && imagePathMatches(pid, binary) {
			pids = append(pids, pid)
		}
		entry.size = uint32(unsafe.Sizeof(entry))
		r, _, _ = procProcess32NextW.Call(snapshot, uintptr(unsafe.Pointer(&entry)))
	}
	return pids, nil
}

// imagePathMatches informa si la imagen del PID coincide con binary. Cualquier
// fallo al abrir o leer el proceso significa "no coincide".
func imagePathMatches(pid int, binary string) bool {
	handle, err := syscall.OpenProcess(syscall.PROCESS_QUERY_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(handle)
	buffer := make([]uint16, 1024)
	size := uint32(len(buffer))
	if err := queryFullProcessImageName(handle, &buffer[0], &size); err != nil {
		return false
	}
	return strings.EqualFold(normalizeImagePath(syscall.UTF16ToString(buffer[:size])), binary)
}

// normalizeImagePath resuelve enlaces y normaliza la ruta para compararla.
func normalizeImagePath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return filepath.Clean(resolved)
	}
	return filepath.Clean(path)
}

// clearReadOnlyAttribute quita FILE_ATTRIBUTE_READONLY si el objetivo lo tiene,
// para que un archivo de solo lectura no se vea como acceso denegado al borrarlo.
func clearReadOnlyAttribute(path string) error {
	ptr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	attrs, _, _ := procGetFileAttributesW.Call(uintptr(unsafe.Pointer(ptr)))
	if attrs == invalidFileAttributes {
		return syscall.EINVAL
	}
	if attrs&fileAttributeReadonly == 0 {
		return nil
	}
	r, _, callErr := procSetFileAttributesW.Call(uintptr(unsafe.Pointer(ptr)), attrs&^fileAttributeReadonly)
	if r == 0 {
		if errno, ok := callErr.(syscall.Errno); ok && errno != 0 {
			return errno
		}
		return syscall.EINVAL
	}
	return nil
}
