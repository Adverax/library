package processes

import (
	"fmt"
	"github.com/adverax/library/core"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func IsProcessExists0(process string) (bool, error) {
	name, body := makeProcessExistsScript("", process)

	dir, err := os.Getwd()
	if err != nil {
		return false, core.WrapError("Getwd", err)
	}

	filename := filepath.Join(dir, name)

	err = ioutil.WriteFile(filename, []byte(body), 0777)
	if err != nil {
		return false, core.WrapError("WriteFile", err)
	}
	defer os.RemoveAll(filename)

	command := exec.Command(makeCmd(filepath.Join(dir, name)))
	command.Dir = dir
	output, err := command.Output()
	if err != nil {
		return false, err
	}

	return strings.Contains(string(output), process), nil
}

func Start(
	app string, // Полный путь к приложению
	args []string, // Параметры приложения
) error {
	dir := filepath.Dir(app)
	err := os.Chdir(dir)
	if err != nil {
		return core.WrapError("Chdir", err)
	}

	name, body := makeStartScript(app, strings.Join(args, " "))
	filename := filepath.Join(dir, name)
	err = ioutil.WriteFile(filename, []byte(body), 0777)
	if err != nil {
		return core.WrapError("WriteFile", err)
	}

	command := exec.Command(makeCmd(filename))
	command.Dir = dir
	HideConsole(command)
	err = command.Start()
	if err != nil {
		return core.WrapError(fmt.Sprintf("Can not start %s", app), err)
	}

	return nil
}

func Reboot(
	app string, // Полный путь к приложению
	args string, // Параметры приложения
	script string, // Тело файла скрипта
) error {
	dir := filepath.Dir(app)
	err := os.Chdir(dir)
	if err != nil {
		return core.WrapError("Chdir", err)
	}

	name, body := makeRebootScript(app, args, script)
	filename := filepath.Join(dir, name)
	err = os.WriteFile(filename, []byte(body), 0777)
	if err != nil {
		return core.WrapError("WriteFile", err)
	}

	command := exec.Command(makeCmd(filename))
	command.Dir = dir
	HideConsole(command)
	err = command.Start()
	if err != nil {
		return core.WrapError(fmt.Sprintf("Can not start %s", app), err)
	}

	return nil
}

/*
func BashOutput(
	name string,
	script string,
) (output string, err error) {
	err = fileAction(
		name,
		script,
		func(cmd *exec.Cmd) error {
			out, err := cmd.Output()
			if err != nil {
				return fmt.Errorf("Output: %w", err)
			}

			output = string(out)
			return nil
		},
	)
	if err != nil {
		return "", err
	}

	return
}

func BashStart(
	name string,
	script string,
) error {
	return fileAction(
		name,
		script,
		func(cmd *exec.Cmd) error {
			err := cmd.Start()
			if err != nil {
				return fmt.Errorf("Start: %w", err)
			}

			return nil
		},
	)
}

func fileAction(
	filename string,
	script string,
	action func(cmd *exec.Cmd) error,
) error {
	if filename == "" {
		filename = "bash_script" + extension
	}

	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("Getwd: %w", err)
	}

	command := exec.Command(makeCmd(filename))
	command.Dir = dir

	filename = filepath.Join(dir, filename)

	err = ioutil.WriteFile(filename, []byte(script), 0777)
	if err != nil {
		return fmt.Errorf("WriteFile: %w", err)
	}
	defer os.RemoveAll(filename)

	return action(command)
}*/
