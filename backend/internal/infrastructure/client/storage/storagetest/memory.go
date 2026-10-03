// Package storagetest provides an in-memory FileStorage for tests.
package storagetest

import (
	"bytes"
	"context"
	"io"
	"sync"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

type MemoryStorage struct {
	mu      sync.Mutex
	Objects map[string][]byte
	Types   map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{Objects: map[string][]byte{}, Types: map[string]string{}}
}

func (m *MemoryStorage) IsConfigured() bool { return true }

func (m *MemoryStorage) Put(_ context.Context, key string, contentType string, data []byte) httperror.AppError {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.Objects[key] = append([]byte(nil), data...)
	m.Types[key] = contentType

	return nil
}

func (m *MemoryStorage) Get(_ context.Context, key string) (storage.FileObject, httperror.AppError) {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, ok := m.Objects[key]
	if !ok {
		return storage.FileObject{}, httperror.NewHTTPError(httperror.NOT_FOUND, "file not found")
	}

	return storage.FileObject{
		Body:        io.NopCloser(bytes.NewReader(data)),
		SizeBytes:   int64(len(data)),
		ContentType: m.Types[key],
	}, nil
}

func (m *MemoryStorage) Delete(_ context.Context, key string) httperror.AppError {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.Objects, key)
	delete(m.Types, key)

	return nil
}

func (m *MemoryStorage) Has(key string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, ok := m.Objects[key]

	return ok
}
