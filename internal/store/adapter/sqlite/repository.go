package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Waloid24/system_design_2/internal/store/domain"
	"github.com/Waloid24/system_design_2/internal/store/usecase"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, details usecase.SubmissionDetails) error {
	a, s := details.Artifact, details.Submission
	if a.ID != s.ArtifactID {
		return errors.New("submission references a different artifact")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO artifacts (id, original_name, size_bytes, created_at)
		VALUES (?, ?, ?, ?)`, a.ID, a.OriginalName, a.SizeBytes, a.CreatedAt.UTC())
	if err != nil {
		return fmt.Errorf("insert artifact: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO submissions (id, student_id, assignment_id, artifact_id, submitted_at)
		VALUES (?, ?, ?, ?, ?)`, s.ID, s.StudentID, s.AssignmentID, s.ArtifactID, s.SubmittedAt.UTC())
	if err != nil {
		return fmt.Errorf("insert submission: %w", err)
	}
	return tx.Commit()
}

func (r *Repository) GetSubmission(ctx context.Context, id string) (usecase.SubmissionDetails, error) {
	var s domain.Submission
	var a domain.Artifact
	err := r.db.QueryRowContext(ctx, `
		SELECT s.id, s.student_id, s.assignment_id, s.artifact_id, s.submitted_at,
		       a.original_name, a.size_bytes, a.created_at
		FROM submissions s JOIN artifacts a ON a.id = s.artifact_id
		WHERE s.id = ?`, id).Scan(
		&s.ID, &s.StudentID, &s.AssignmentID, &s.ArtifactID, &s.SubmittedAt,
		&a.OriginalName, &a.SizeBytes, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return usecase.SubmissionDetails{}, domain.ErrSubmissionNotFound
	}
	if err != nil {
		return usecase.SubmissionDetails{}, err
	}
	a.ID = s.ArtifactID
	return usecase.SubmissionDetails{Submission: s, Artifact: a}, nil
}

func (r *Repository) ListByAssignment(ctx context.Context, assignmentID string) ([]domain.Submission, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, student_id, assignment_id, artifact_id, submitted_at
		FROM submissions WHERE assignment_id = ?
		ORDER BY submitted_at, id`, assignmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.Submission, 0)
	for rows.Next() {
		var s domain.Submission
		if err := rows.Scan(&s.ID, &s.StudentID, &s.AssignmentID, &s.ArtifactID, &s.SubmittedAt); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

func (r *Repository) GetArtifact(ctx context.Context, id string) (domain.Artifact, error) {
	var a domain.Artifact
	err := r.db.QueryRowContext(ctx, `
		SELECT id, original_name, size_bytes, created_at
		FROM artifacts WHERE id = ?`, id).Scan(&a.ID, &a.OriginalName, &a.SizeBytes, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Artifact{}, domain.ErrArtifactNotFound
	}
	return a, err
}
