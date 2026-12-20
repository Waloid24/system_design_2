package archive

import (
	"archive/zip"
	"bytes"
	"io"

	"github.com/Waloid24/system_design_2/internal/analysis/domain"
)

const (
	maxEntries = 1000
	maxBytes   = 50 << 20
)

type ZIPReader struct{}

func (ZIPReader) Inspect(data []byte) domain.ArchiveResult {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return domain.ArchiveInvalid
	}
	if len(r.File) > maxEntries {
		return domain.ArchiveLimitExceeded
	}

	remaining := int64(maxBytes)
	result := domain.ArchiveEmpty
	for _, entry := range r.File {
		if entry.UncompressedSize64 > uint64(remaining) {
			return domain.ArchiveLimitExceeded
		}
		file, err := entry.Open()
		if err != nil {
			return domain.ArchiveInvalid
		}
		// Read through EOF for ZIP checksum verification, even after finding a non-empty file.
		n, readErr := io.Copy(io.Discard, io.LimitReader(file, remaining+1))
		closeErr := file.Close()
		if n > remaining {
			return domain.ArchiveLimitExceeded
		}
		if readErr != nil || closeErr != nil {
			return domain.ArchiveInvalid
		}
		remaining -= n
		if entry.Mode().IsRegular() && n > 0 {
			result = domain.ArchiveNonEmpty
		}
	}
	return result
}
