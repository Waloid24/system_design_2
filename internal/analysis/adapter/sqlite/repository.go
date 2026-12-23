package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Waloid24/system_design_2/internal/analysis/domain"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateIfAbsent(ctx context.Context, report domain.BuildReport) (bool, error) {
	checks, err := json.Marshal(report.Checks)
	if err != nil {
		return false, fmt.Errorf("encode checks: %w", err)
	}
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO build_reports (id, submission_id, assignment_id, status, success, checks, analyzed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(submission_id) DO NOTHING`,
		report.ID, report.SubmissionID, report.AssignmentID, report.Status,
		report.Success, string(checks), report.AnalyzedAt.UTC())
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

const selectReport = `
	SELECT id, submission_id, assignment_id, status, success, checks, analyzed_at
	FROM build_reports`

func (r *Repository) GetBySubmissionID(ctx context.Context, submissionID string) (domain.BuildReport, error) {
	row := r.db.QueryRowContext(ctx, selectReport+" WHERE submission_id = ?", submissionID)
	report, err := scanReport(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.BuildReport{}, domain.ErrReportNotFound
	}
	return report, err
}

func (r *Repository) ListByAssignment(ctx context.Context, assignmentID string) ([]domain.BuildReport, error) {
	rows, err := r.db.QueryContext(ctx, selectReport+" WHERE assignment_id = ? ORDER BY analyzed_at, id", assignmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reports := make([]domain.BuildReport, 0)
	for rows.Next() {
		report, err := scanReport(rows)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, rows.Err()
}

func scanReport(row interface{ Scan(...any) error }) (domain.BuildReport, error) {
	var report domain.BuildReport
	var checks string
	err := row.Scan(&report.ID, &report.SubmissionID, &report.AssignmentID, &report.Status,
		&report.Success, &checks, &report.AnalyzedAt)
	if err != nil {
		return domain.BuildReport{}, err
	}
	if err := json.Unmarshal([]byte(checks), &report.Checks); err != nil {
		return domain.BuildReport{}, fmt.Errorf("decode checks: %w", err)
	}
	return report, nil
}
