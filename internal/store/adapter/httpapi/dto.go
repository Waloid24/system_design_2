package httpapi

import (
	"time"

	"github.com/Waloid24/system_design_2/internal/store/domain"
	"github.com/Waloid24/system_design_2/internal/store/usecase"
)

type submissionDTO struct {
	ID           string    `json:"id"`
	StudentID    string    `json:"student_id"`
	AssignmentID string    `json:"assignment_id"`
	ArtifactID   string    `json:"artifact_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

type artifactDTO struct {
	ID           string    `json:"id"`
	OriginalName string    `json:"original_name"`
	SizeBytes    int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
}

type detailsDTO struct {
	Submission submissionDTO `json:"submission"`
	Artifact   artifactDTO   `json:"artifact"`
}

func submissionResponse(s domain.Submission) submissionDTO {
	return submissionDTO(s)
}

func detailsResponse(d usecase.SubmissionDetails) detailsDTO {
	return detailsDTO{
		Submission: submissionResponse(d.Submission),
		Artifact:   artifactDTO(d.Artifact),
	}
}
