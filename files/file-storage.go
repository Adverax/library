package files

import "io/ioutil"

type FileStorage struct {
	filename string
}

func (that *FileStorage) Load() ([]byte, error) {
	return ReadFileOrDefaults(that.filename, []byte("{}"))
}

func (that *FileStorage) Save(data []byte) error {
	return ioutil.WriteFile(that.filename, data, 0660)
}

func NewFileStorage(filename string) *FileStorage {
	return &FileStorage{
		filename: filename,
	}
}
