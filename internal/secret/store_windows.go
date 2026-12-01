//go:build windows

package secret

import (
	"errors"
	"syscall"
	"unsafe"
)

const (
	// credTypeGeneric corresponde a CRED_TYPE_GENERIC.
	credTypeGeneric = 1
	// credPersistLocalMachine corresponde a CRED_PERSIST_LOCAL_MACHINE.
	credPersistLocalMachine = 2
	// userName identifica al dueño de la credencial dentro del administrador (S4).
	userName = "pulso"
)

var (
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	procCredWriteW  = advapi32.NewProc("CredWriteW")
	procCredReadW   = advapi32.NewProc("CredReadW")
	procCredDeleteW = advapi32.NewProc("CredDeleteW")
	procCredFree    = advapi32.NewProc("CredFree")
)

// target resuelve el TargetName de la credencial a partir de su nombre. Es una
// variable para que las pruebas usen credenciales de prueba y no toquen las
// reales.
var target = func(name string) string { return "pulso:" + name }

// filetime replica FILETIME de Windows.
type filetime struct {
	low  uint32
	high uint32
}

// credentialW replica CREDENTIALW de wincred.h.
type credentialW struct {
	flags              uint32
	credType           uint32
	targetName         *uint16
	comment            *uint16
	lastWritten        filetime
	credentialBlobSize uint32
	credentialBlob     *byte
	persist            uint32
	attributeCount     uint32
	attributes         uintptr
	targetAlias        *uint16
	userName           *uint16
}

func saveSecret(name, value string) error {
	targetPtr, err := syscall.UTF16PtrFromString(target(name))
	if err != nil {
		return err
	}
	userPtr, err := syscall.UTF16PtrFromString(userName)
	if err != nil {
		return err
	}
	blob := []byte(value)
	var blobPtr *byte
	if len(blob) > 0 {
		blobPtr = &blob[0]
	}
	cred := credentialW{
		credType:           credTypeGeneric,
		targetName:         targetPtr,
		credentialBlobSize: uint32(len(blob)),
		credentialBlob:     blobPtr,
		persist:            credPersistLocalMachine,
		userName:           userPtr,
	}
	r, _, _ := procCredWriteW.Call(uintptr(unsafe.Pointer(&cred)), 0)
	if r == 0 {
		return errors.New("Windows could not store the credential")
	}
	return nil
}

func loadSecret(name string) string {
	targetPtr, err := syscall.UTF16PtrFromString(target(name))
	if err != nil {
		return ""
	}
	var out *credentialW
	r, _, _ := procCredReadW.Call(
		uintptr(unsafe.Pointer(targetPtr)),
		credTypeGeneric,
		0,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 || out == nil {
		return ""
	}
	defer procCredFree.Call(uintptr(unsafe.Pointer(out)))
	if out.credentialBlobSize == 0 || out.credentialBlob == nil {
		return ""
	}
	return string(unsafe.Slice(out.credentialBlob, int(out.credentialBlobSize)))
}

func deleteSecret(name string) error {
	targetPtr, err := syscall.UTF16PtrFromString(target(name))
	if err != nil {
		return err
	}
	r, _, callErr := procCredDeleteW.Call(uintptr(unsafe.Pointer(targetPtr)), credTypeGeneric, 0)
	if r != 0 {
		return nil
	}
	// Una credencial que no existe no es un error al borrar.
	if errno, ok := callErr.(syscall.Errno); ok && errno == syscall.ERROR_NOT_FOUND {
		return nil
	}
	return errors.New("Windows could not delete the credential")
}
