package domain

import (
	"strings"
	"time"
)

type Artifact struct {
	ID           string
	OriginalName string
	SizeBytes    int64
	CreatedAt    time.Time
}

func (a Artifact) Validate() error {
	if strings.TrimSpace(a.OriginalName) == "" {
		return ErrMissingFileName
	}
	return nil
}
