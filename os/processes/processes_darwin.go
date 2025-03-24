//go:build darwin
// +build darwin

package processes

import (
	"os/exec"
	"path/filepath"
	"strings"
)

const extension = ""

func HideConsole(cmd *exec.Cmd) {
}

func makeCmd(cmd string) string {
	return "./" + cmd
}

func makeStartScript(
	app string, // Application name
	args string, // Application arguments
) (filename string, body string) {
	filename = "start_script" + extension

	source := `
cd ` + filepath.Dir(app) + `
./` + filepath.Base(app) + args + `&`

	return makeScript(filename, source)
}

func makeRebootScript(
	app string, // Application name
	args string, // Application arguments
	script string, // Advanced script
) (filename string, body string) {
	filename = "reboot_script" + extension
	source := `
APP=` + filepath.Base(app) + `
ROOT=` + filepath.Dir(app) + `
rm $ROOT/` + filename + `

while ps axg | grep -vw grep | grep -w $APP > /dev/null; do sleep 1; done

` + script + `

cd $ROOT
./$APP ` + args + `&`
	return makeScript(filename, source)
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

	return makeScript(
		filename2,
		"ps axg | grep -vw grep | grep -w "+process,
	)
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

	return filename2, `#!/bin/bash

` + script
}

func Executable(name string) string {
	return name
}

func Command(script string) *exec.Cmd {
	return exec.Command("bash", "-c", script)
}

func IsProcessExists(processName string) (bool, error) {
	cmd := exec.Command("pgrep", processName)
	output, err := cmd.Output()
	if err != nil {
		// Если процесс не найден, pgrep возвращает статус выхода 1
		if exitError, ok := err.(*exec.ExitError); ok && exitError.ExitCode() == 1 {
			return false, nil
		}
		return false, err
	}

	// Если процесс найден, pgrep возвращает его PID
	return strings.TrimSpace(string(output)) != "", nil
}

func TerminateProcess(processName string) error {
	cmd := exec.Command("pkill", "-f", processName)
	err := cmd.Run()
	if err != nil {
		return err
	}

	return nil
}
