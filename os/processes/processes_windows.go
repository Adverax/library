//go:build windows
// +build windows

package processes

import (
	"golang.org/x/sys/windows"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const extension = ".bat"

func HideConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

func makeCmd(cmd string) string {
	return cmd
}

func makeStartScript(
	app string, // Application path
	args string, // Application arguments
) (filename string, body string) {
	const scriptName = "start_script" + extension

	source := `start ./` + Executable(filepath.Base(app)) + ` ` + args

	return makeScript(scriptName, source)
}

func makeRebootScript(
	app string, // Application path
	args string, // Application arguments
	script string, // Advanced script
) (filename string, body string) {
	const scriptName = "reboot_script" + extension

	dir := filepath.Dir(app)

	source := `@ECHO OFF

SET APP=` + app + `
SET DIR=` + dir + `

# del %DIR%\` + scriptName + `

:LOOP
tasklist /fi "IMAGENAME eq %APP%" | findstr /C:"%APP%" 1>nul 2>&1
IF ERRORLEVEL 1 (
  GOTO CONTINUE
) ELSE (
  TIMEOUT /T 1
  GOTO LOOP
)

:CONTINUE

` + script + `

cd %DIR%
start %APP% ` + args + `

:End1
`
	return makeScript(scriptName, source)
}

func makeProcessExistsScript(
	filename string,
	process string,
) (
	filename2 string,
	body string,
) {
	if filename == "" {
		filename2 = "process_script" + extension
	} else {
		filename2 = filename
	}

	script := `tasklist /fi "IMAGENAME eq ` + process + `"`
	return makeScript(filename2, script)
}

func makeScript(
	filename string,
	script string,
) (filename2 string, body string) {
	if filename == "" {
		filename2 = "bootstrap_script" + extension
	} else {
		filename2 = filename
	}

	return filename2, script
}

func Executable(name string) string {
	return MakeExtension(name, "exe")
}

func MakeExtension(filename string, ext string) string {
	parts := strings.Split(filepath.Base(filename), ".")
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return filename + "." + ext
	default:
		return strings.Join(parts[:len(parts)-1], ".") + "." + ext
	}
}

func Command(script string) *exec.Cmd {
	//return exec.Command("powershell", "-Command", script)
	return exec.Command("cmd", "/C", script)
}

var (
	kernel32                     = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32Snapshot = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32First           = kernel32.NewProc("Process32FirstW")
	procProcess32Next            = kernel32.NewProc("Process32NextW")
)

type PROCESSENTRY32 struct {
	Size            uint32
	Usage           uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	Threads         uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [260]uint16
}

func IsProcessExists1(processName string) (bool, error) {
	snapshot, _, err := procCreateToolhelp32Snapshot.Call(syscall.TH32CS_SNAPPROCESS, 0)
	if snapshot == 0 {
		return false, err
	}
	defer syscall.CloseHandle(syscall.Handle(snapshot))

	var entry PROCESSENTRY32
	entry.Size = uint32(unsafe.Sizeof(entry))
	res, _, _ := procProcess32First.Call(snapshot, uintptr(unsafe.Pointer(&entry)))
	for res != 0 {
		exeName := syscall.UTF16ToString(entry.ExeFile[:])
		if exeName == processName {
			return true, nil
		}
		res, _, _ = procProcess32Next.Call(snapshot, uintptr(unsafe.Pointer(&entry)))
	}

	return false, nil
}

func IsProcessExists2(processName string) (bool, error) {
	// Получаем дескриптор снапшота всех процессов в системе
	handle, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false, err
	}
	defer windows.CloseHandle(handle)

	// Подготавливаем структуру для информации о процессе
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	// Проходим по списку всех процессов
	if err := windows.Process32First(handle, &entry); err != nil {
		return false, err
	}

	for {
		// Получаем имя процесса и проверяем, совпадает ли с искомым
		exeName := windows.UTF16ToString(entry.ExeFile[:])
		if strings.EqualFold(exeName, processName) {
			return true, nil
		}

		// Переходим к следующему процессу
		err := windows.Process32Next(handle, &entry)
		if err != nil {
			if err == syscall.ERROR_NO_MORE_FILES {
				break
			}
			return false, err
		}
	}

	return false, nil
}

func IsProcessExists(processName string) (bool, error) {
	cmd := exec.Command("tasklist")
	HideConsole(cmd)
	output, err := cmd.Output()
	if err != nil {
		return false, err
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, processName) {
			return true, nil
		}
	}

	return false, nil
	//return strings.Contains(string(output), processName), nil
}

func TerminateProcess(processName string) error {
	cmd := exec.Command("taskkill", "/IM", processName, "/F")

	err := cmd.Run()
	if err != nil {
		return err
	}

	return nil
}
