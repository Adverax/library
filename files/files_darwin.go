//go:build darwin
// +build darwin

package files

import (
	"fmt"
	"io"
	"os"
)

// CopyFile makes copy of file
func CopyFile(src, dst string) error {
	// log.DoDebugln("COPY FILE ", src, dst)

	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("Open: %w", err)
	}
	defer srcFile.Close()

	destFile, err := os.Create(dst) // creates if file doesn't exist
	if err != nil {
		return fmt.Errorf("Create: %w", err)
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, srcFile) // check first var for number of bytes copied
	if err != nil {
		return err
	}

	err = destFile.Sync()
	if err != nil {
		return err
	}

	info, err := srcFile.Stat()
	if err != nil {
		return fmt.Errorf("Stat1: %w", err)
	}

	_ = destFile.Chmod(info.Mode())
	//if err != nil {
	//	return fmt.Errorf("Stat2: %w", err)
	//}

	//log.Println("MODE", info.Mode())
	return nil
}

func Executable(name string) string {
	return name
}
