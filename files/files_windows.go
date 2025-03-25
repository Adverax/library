//go:build windows
// +build windows

package files

import (
	"strings"
	"syscall"
	"unsafe"
)

var (
	modkernel32   = syscall.NewLazyDLL("kernel32.dll")
	procCopyFileW = modkernel32.NewProc("CopyFileW")
)

func CopyFile(src, dst string) error {
	srcPtr, _ := syscall.UTF16PtrFromString(src)
	dstPtr, _ := syscall.UTF16PtrFromString(dst)
	failIfExistsInt := 0
	ret, _, err := procCopyFileW.Call(
		uintptr(unsafe.Pointer(srcPtr)),
		uintptr(unsafe.Pointer(dstPtr)),
		uintptr(failIfExistsInt),
	)
	if ret == 0 {
		return err
	}
	return nil
}

func Executable(name string) string {
	if strings.HasSuffix(name, ".exe") {
		return name
	}
	return name + ".exe"
}
