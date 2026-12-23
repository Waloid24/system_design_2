package usecase

import "errors"

var (
	ErrArtifactNotFound = errors.New("artifact not found")
	ErrStoreUnavailable = errors.New("store is unavailable")
	ErrStoreTimeout     = errors.New("store request timed out")
	ErrStoreResponse    = errors.New("invalid response from store")
)
