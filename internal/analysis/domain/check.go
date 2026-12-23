package domain

type CheckResult struct {
	Name    string
	Passed  bool
	Message string
}

type ArchiveResult int

const (
	ArchiveInvalid ArchiveResult = iota
	ArchiveLimitExceeded
	ArchiveEmpty
	ArchiveNonEmpty
)

type ArchiveReader interface {
	Inspect(data []byte) ArchiveResult
}
