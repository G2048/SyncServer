package core

import "testing"

type response []byte
type payload = []byte

func f(r response) {
}
func Test(t *testing.T) {
	b := []byte("ffff")
	f(b)
	br := payload("ffff")
	f(br)
}
func TestSaveFile(t *testing.T) {
	file := File{
		Name:    "test_file",
		Payload: []byte("Hello world!\n"),
	}

	file_second := File{
		Name:    "test_file",
		Payload: []byte("Only world\n"),
	}
	size, err := UploadFile(file)
	t.Log(size)
	if err != nil {
		t.Fatal(err)
	}

	size, err = UploadFile(file_second)
	t.Log(size)
	if err != nil {
		t.Fatal(err)
	}
}
