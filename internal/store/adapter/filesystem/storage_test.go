package filesystem_test

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/google/uuid"

	"github.com/Waloid24/system_design_2/internal/store/adapter/filesystem"
	"github.com/Waloid24/system_design_2/internal/store/domain"
)

func TestEmptyArtifactLifecycle(t *testing.T) {
	ctx := context.Background()
	store, err := filesystem.NewStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.NewString()
	if n, err := store.Save(ctx, id, strings.NewReader("")); err != nil || n != 0 {
		t.Fatalf("save empty file: %d bytes, %v", n, err)
	}
	if _, err := store.Save(ctx, id, strings.NewReader("replacement")); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected duplicate id error, got %v", err)
	}
	file, err := store.Open(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(file)
	file.Close()
	if err != nil || len(data) != 0 {
		t.Fatalf("expected empty file, got %q, %v", data, err)
	}
	if err := store.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Open(ctx, id); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Fatalf("unexpected error after delete: %v", err)
	}
}

func TestInterruptedUpload(t *testing.T) {
	dir := t.TempDir()
	store, err := filesystem.NewStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	src := io.MultiReader(strings.NewReader("partial"), iotest.ErrReader(io.ErrUnexpectedEOF))
	if _, err := store.Save(context.Background(), uuid.NewString(), src); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("unexpected upload error: %v", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("expected no leftover files, got %v, %v", entries, err)
	}
}
