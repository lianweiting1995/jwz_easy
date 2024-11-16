package storage

import (
	"context"
	"io"
)

type Storage struct {
	factory IStorage
}

type IStorage interface {
	Save(ctx context.Context, reader io.Reader, path string) error
}

func NewStorage(storage IStorage) Storage {
	return Storage{
		factory: storage,
	}
}

func (s Storage) Save(ctx context.Context, reader io.Reader, path string) error {
	return s.factory.Save(ctx, reader, path)
}
