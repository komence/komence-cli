package keychain

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

const (
	credentialGeneric      = 1
	persistOnThisComputer  = 2
	errorNotFound          = syscall.Errno(1168)
	longestWindowsPassword = 2560
)

var (
	advapi32         = syscall.NewLazyDLL("advapi32.dll")
	credentialWrite  = advapi32.NewProc("CredWriteW")
	credentialRead   = advapi32.NewProc("CredReadW")
	credentialDelete = advapi32.NewProc("CredDeleteW")
	credentialFree   = advapi32.NewProc("CredFree")
)

// credential is CREDENTIALW of wincred.h.
type credential struct {
	flags, kind        uint32
	target, comment    *uint16
	lastWritten        syscall.Filetime
	blobSize           uint32
	blob               *byte
	persist, attrCount uint32
	attributes         uintptr
	alias, user        *uint16
}

type windows struct{}

// System is the keychain of this computer.
func System() Store { return windows{} }

func (windows) Name() string { return "the Windows Credential Manager" }

func target(place string) (*uint16, error) { return syscall.UTF16PtrFromString(service + ":" + place) }

func (windows) Get(place string) ([]byte, error) {
	name, err := target(place)
	if err != nil {
		return nil, err
	}
	var found *credential
	done, _, failure := credentialRead.Call(uintptr(unsafe.Pointer(name)), credentialGeneric, 0, uintptr(unsafe.Pointer(&found)))
	if done == 0 {
		return nil, windowsError(failure)
	}
	defer credentialFree.Call(uintptr(unsafe.Pointer(found)))
	return append([]byte(nil), unsafe.Slice(found.blob, found.blobSize)...), nil
}

func (windows) Set(place string, secret []byte) error {
	name, err := target(place)
	if err != nil {
		return err
	}
	if len(secret) == 0 || len(secret) > longestWindowsPassword {
		return errors.New("the Windows Credential Manager cannot keep an access of this size")
	}
	kept := credential{
		kind: credentialGeneric, target: name, user: name, persist: persistOnThisComputer,
		blobSize: uint32(len(secret)), blob: &secret[0],
	}
	if done, _, failure := credentialWrite.Call(uintptr(unsafe.Pointer(&kept)), 0); done == 0 {
		return windowsError(failure)
	}
	return nil
}

func (windows) Delete(place string) error {
	name, err := target(place)
	if err != nil {
		return err
	}
	done, _, failure := credentialDelete.Call(uintptr(unsafe.Pointer(name)), credentialGeneric, 0)
	if err := windowsError(failure); done == 0 && !errors.Is(err, ErrNone) {
		return err
	}
	return nil
}

func windowsError(failure error) error {
	if errors.Is(failure, errorNotFound) {
		return ErrNone
	}
	return fmt.Errorf("the Windows Credential Manager answered: %w", failure)
}
