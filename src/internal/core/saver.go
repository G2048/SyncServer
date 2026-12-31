package core

import (
	"os"
	"path/filepath"
)

const SavePath = "uploads"

type File struct {
	Name    string
	Payload []byte
}

func SaveFile(sf File) (int, error) {
	err := os.MkdirAll(SavePath, 775)
	if err != nil {
		panic(err)
	}
	f, err := os.OpenFile(filepath.Join(SavePath, sf.Name), os.O_RDWR|os.O_CREATE|os.O_TRUNC, os.ModePerm)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	return f.Write(sf.Payload)
}
