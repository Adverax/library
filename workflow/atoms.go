package workflow

import (
	"github.com/adverax/library/access"
	"github.com/adverax/library/core"
	"github.com/adverax/library/types/json"
	"path/filepath"
	"proxima/wfKeeper/lib/files/backups"
)

// NewAtoms returns a new atoms thread safe reader-writer
// That is based on a file storage.
// The file "atoms.json" is located in the current work directory.
func NewAtoms(capacity int) (access.ReaderWriter, error) {
	workDir, err := core.CurrentWorkDir()
	if err != nil {
		return nil, err
	}

	filename := filepath.Join(workDir, "atoms.json")

	storage, err := backups.NewFileBuilder().
		FileName(filename).
		Capacity(capacity).
		Validator(backups.JsonValidator).
		Defaults([]byte(`{}`)).
		Build()
	if err != nil {
		return nil, err
	}

	return access.NewReaderWriter(
		access.NewSafeGetterSetter(
			access.NewStorageGetterSetter(
				make(json.Map),
				storage,
			),
		),
	), nil
}
