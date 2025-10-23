package file

import (
	"fmt"

	"github.com/google/uuid"
)

type File struct {
	UUID uuid.UUID
	Name string
	Data []byte
}

func (f *File) String() string {
	return fmt.Sprintf("File(%s, %s)", f.Name, f.UUID.String())
}

func NewFile(filename string, blob []byte) (*File, error) {
	fileUUID, err := uuid.NewUUID()
	if err != nil {
		return nil, err
	}
	return &File{
		UUID: fileUUID,
		Name: filename,
		Data: blob,
	}, err
}
