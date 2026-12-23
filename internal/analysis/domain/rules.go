package domain

import (
	"path/filepath"
	"strings"
)

func CheckFile(name string, data []byte, reader ArchiveReader) []CheckResult {
	if len(data) == 0 {
		return []CheckResult{{Name: "non_empty", Message: "File is empty"}}
	}
	checks := []CheckResult{{Name: "non_empty", Passed: true, Message: "File is not empty"}}
	if !strings.EqualFold(filepath.Ext(name), ".zip") {
		return checks
	}

	result := reader.Inspect(data)
	switch result {
	case ArchiveInvalid:
		return append(checks, CheckResult{Name: "valid_archive", Message: "Invalid or unreadable ZIP archive"})
	case ArchiveLimitExceeded:
		return append(checks, CheckResult{Name: "valid_archive", Message: "ZIP archive exceeds processing limits"})
	}
	checks = append(checks, CheckResult{Name: "valid_archive", Passed: true, Message: "ZIP archive is valid"})
	if result == ArchiveNonEmpty {
		return append(checks, CheckResult{Name: "non_empty_content", Passed: true, Message: "Found a non-empty file"})
	}
	return append(checks, CheckResult{Name: "non_empty_content", Message: "Archive contains no non-empty files"})
}
