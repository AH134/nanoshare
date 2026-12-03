package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

var errReadFailed = errors.New("read failed")

type failingReader struct {
	failed bool
}

func (r *failingReader) Read(p []byte) (int, error) {
	if !r.failed {
		r.failed = true
		return copy(p, "partial upload"), nil
	}
	return 0, errReadFailed
}

func TestLocalStorageSaveRemovesPartialFileOnReadError(t *testing.T) {
	dir := t.TempDir()
	store, err := NewLocalStorage(dir)
	if err != nil {
		t.Fatal(err)
	}

	err = store.Save(context.Background(), "upload", &failingReader{})
	if !errors.Is(err, errReadFailed) {
		t.Fatalf("Save() error = %v, want %v", err, errReadFailed)
	}

	if _, err := os.Stat(filepath.Join(dir, "upload")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial upload still exists, stat error = %v", err)
	}
}
