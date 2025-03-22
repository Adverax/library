package workflow

import (
	"github.com/adverax/library/access"
	"github.com/adverax/library/files"
	"github.com/adverax/library/types/json"
	"path/filepath"
)

// NewAtoms returns a new atoms thread safe reader-writer
// That is based on a file storage.
// The file "atoms.json" is located in the current work directory.
func NewAtoms() (access.ReaderWriter, error) {
	workDir, err := files.CurrentWorkDir()
	if err != nil {
		return nil, err
	}

	filename := filepath.Join(workDir, "atoms.json")

	return access.NewReaderWriter(
		access.NewSafeGetterSetter(
			access.NewStorageGetterSetter(
				make(json.Map),
				files.NewFileStorage(filename),
			),
		),
	), nil
}
