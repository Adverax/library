package files

import (
	"context"
	"crypto/md5"
	"fmt"
	"github.com/adverax/library/core"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"

	"github.com/adverax/library/filters"
)

// FileExists checks file existing.
func FileExists(filepath string) bool {
	if _, err := os.Stat(filepath); err == nil {
		return true
	} else {
		return false
	}
}

// ReadFileOrDefaults allows read file (if exists) or get defaults.
func ReadFileOrDefaults(filename string, defaults []byte) ([]byte, error) {
	if FileExists(filename) {
		data, err := ioutil.ReadFile(filename)
		if err != nil {
			return nil, err
		}
		return data, nil
	}
	return defaults, nil
}

// FileHash returns md5 hash of file
func FileHash(filename string) (string, error) {
	f, err := os.Open(filename)
	if err != nil {
		return "", core.WrapError("Open", err)
	}
	defer f.Close()

	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// DirHash returns md5 hash of directory.
// All files sorted by alphabet, so for any persistent folder hash is const.
func DirHash(
	ctx context.Context,
	source string,
	filter filters.Filter,
) (string, error) {
	hs := make(map[string]string)
	files := make([]string, 0)

	var err = filepath.Walk(
		source,
		func(path string, info os.FileInfo, err error) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			relPath, err := filepath.Rel(source, path)
			if err != nil {
				return core.WrapError("filepath.Rel", err)
			}
			if relPath == "." {
				return nil
			}
			var h string
			if info.IsDir() {
				h, err = DirHash(ctx, path, filter)
			} else {
				if filter != nil && !filter.IsMatch(relPath) {
					return nil
				}
				h, err = FileHash(path)
				if err != nil {
					return err
				}
			}
			hs[path] = h
			files = append(files, path)
			return nil
		},
	)
	if err != nil {
		return "", err
	}

	sort.Strings(files)

	h := md5.New()
	for _, file := range files {
		hh := hs[file]
		h.Write([]byte(hh))
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// CopyDir copies content of folder source into folder destination
func CopyDir(
	source string, // Source folder path
	destination string, // Destination folder path
	filter filters.Filter,
) error {
	err := filepath.Walk(
		source,
		func(path string, info os.FileInfo, err error) error {
			relPath, err := filepath.Rel(source, path)
			if err != nil {
				return core.WrapError("filepath.Rel", err)
			}
			if relPath == "." {
				return nil
			}
			if filter != nil && !filter.IsMatch(relPath) {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			src := path
			dst := filepath.Join(destination, relPath)
			if info.IsDir() {
				// _ = os.RemoveAll(dst)
				info, err := os.Stat(src)
				if err != nil {
					return core.WrapError("Stat", err)
				}
				err = os.MkdirAll(dst, info.Mode())
				if err != nil {
					return core.WrapError("Mkdir", err)
				}
				return nil
				//log.Debugln("COPY DIR", src, dst)
				//return CopyDir(src, dst, filter)
			} else {
				err := CopyFile(src, dst)
				if err != nil {
					return core.WrapError("CopyFile", err)
				}
				return nil
			}
		},
	)
	return err
}

func TraverseDir(
	source string,
	filter filters.Filter,
	allowDir bool,
) (files []string, err error) {
	e := filepath.Walk(
		source,
		func(path string, info os.FileInfo, err error) error {
			relPath, err := filepath.Rel(source, path)
			if err != nil {
				return core.WrapError("filepath.Rel", err)
			}
			if relPath == "." {
				return nil
			}
			if info.IsDir() {
				fs, err := TraverseDir(path, filter, allowDir)
				if err != nil {
					return err
				}
				if allowDir {
					files = append(files, path)
				}
				files = append(files, fs...)
			} else {
				if filter != nil && !filter.IsMatch(relPath) {
					return nil
				}
			}
			files = append(files, path)
			return nil
		},
	)
	if e != nil {
		return nil, e
	}

	return files, nil
}

// CurrentWorkDir returns current working directory
func CurrentWorkDir() (string, error) {
	return filepath.Abs(filepath.Dir(os.Args[0]))
}
