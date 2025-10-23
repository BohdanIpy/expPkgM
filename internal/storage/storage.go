package storage

import (
	"fmt"

	"github.com/BohdanIpy/256_modules/v2/internal/file"
	"github.com/google/uuid"
)

type Storage struct {
	file map[uuid.UUID]*file.File
}

func NewStorage(empty string) *Storage {
	return &Storage{
		file: make(map[uuid.UUID]*file.File),
	}
}

func (s *Storage) Upload(filename string, blob []byte) (*file.File, error) {
	file, err := file.NewFile(filename, blob)
	if err != nil {
		return nil, err
	}
	s.file[file.UUID] = file
	return file, nil
}

func (s *Storage) GetById(fileUuid uuid.UUID) (*file.File, error) {
	elem, found := s.file[fileUuid]
	if !found {
		return nil, fmt.Errorf("FileNotFound with id %s", fileUuid.String())
	}
	return elem, nil
}
