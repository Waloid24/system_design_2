package usecase

import "github.com/Waloid24/system_design_2/internal/analysis/domain"

type Service struct {
	reports   ReportRepository
	artifacts ArtifactProvider
	archives  domain.ArchiveReader
}

func NewService(reports ReportRepository, artifacts ArtifactProvider, archives domain.ArchiveReader) *Service {
	return &Service{reports: reports, artifacts: artifacts, archives: archives}
}
