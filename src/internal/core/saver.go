package core

import (
	"io"
	"os"
	"path/filepath"
)

const SavePath = "uploads"

func SaveFile(name string, body io.Reader) (int64, error) {
	err := os.MkdirAll(SavePath, 0o775)
	if err != nil {
		return 0, err
	}

	f, err := os.OpenFile(filepath.Join(SavePath, name), os.O_RDWR|os.O_CREATE|os.O_TRUNC, os.ModePerm)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	return io.Copy(f, body)
}
