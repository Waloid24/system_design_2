package sqlite_test

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Waloid24/system_design_2/internal/store/adapter/filesystem"
	"github.com/Waloid24/system_design_2/internal/store/adapter/sqlite"
	"github.com/Waloid24/system_design_2/internal/store/domain"
	"github.com/Waloid24/system_design_2/internal/store/usecase"
)

func TestStoreAfterReopen(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "store")
	open := func() (*usecase.Service, func() error) {
		t.Helper()
		db, err := sqlite.Open(filepath.Join(dir, "store.db"))
		if err != nil {
			t.Fatal(err)
		}
		storage, err := filesystem.NewStorage(filepath.Join(dir, "artifacts"))
		if err != nil {
			db.Close()
			t.Fatal(err)
		}
		return usecase.NewService(sqlite.NewRepository(db), storage), db.Close
	}

	store, closeDB := open()
	var attempts []usecase.SubmissionDetails
	for _, assignment := range []string{"hw-2", "hw-1", "hw-2"} {
		details, err := store.CreateSubmission(ctx, usecase.CreateSubmissionInput{
			StudentID: "ivanov", AssignmentID: assignment,
			FileName: "work.txt", File: strings.NewReader("content"),
		})
		if err != nil {
			t.Fatal(err)
		}
		attempts = append(attempts, details)
	}
	if err := closeDB(); err != nil {
		t.Fatal(err)
	}

	store, closeDB = open()
	defer closeDB()
	first := attempts[0]
	got, err := store.GetSubmission(ctx, first.Submission.ID)
	if err != nil || got != first {
		t.Fatalf("got %+v, %v; want %+v", got, err, first)
	}
	list, err := store.ListAssignmentSubmissions(ctx, "hw-2")
	if err != nil || len(list) != 2 || list[0] != first.Submission || list[1] != attempts[2].Submission {
		t.Fatalf("unexpected assignment submissions: %+v, %v", list, err)
	}
	meta, file, err := store.GetArtifact(ctx, first.Submission.ArtifactID)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil || meta != first.Artifact || string(data) != "content" {
		t.Fatalf("unexpected artifact: %+v, %q, %v", meta, data, err)
	}
}

func TestCreateRollsBackArtifactOnDuplicateSubmission(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := sqlite.NewRepository(db)
	details := usecase.SubmissionDetails{
		Submission: domain.Submission{ID: "s1", ArtifactID: "a1", StudentID: "ivanov", AssignmentID: "hw-2"},
		Artifact:   domain.Artifact{ID: "a1", OriginalName: "work.txt"},
	}
	if err := repo.Create(ctx, details); err != nil {
		t.Fatal(err)
	}
	details.Submission.ArtifactID, details.Artifact.ID = "a2", "a2"
	if err := repo.Create(ctx, details); err == nil {
		t.Fatal("duplicate submission accepted")
	}
	if _, err := repo.GetArtifact(ctx, "a2"); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Fatalf("expected second artifact to be rolled back, got %v", err)
	}
	if _, err := repo.GetSubmission(ctx, "missing"); !errors.Is(err, domain.ErrSubmissionNotFound) {
		t.Fatalf("unexpected lookup error: %v", err)
	}
}
