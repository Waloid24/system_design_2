package archive_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"testing"

	"github.com/Waloid24/system_design_2/internal/analysis/adapter/archive"
	"github.com/Waloid24/system_design_2/internal/analysis/domain"
)

type entry struct {
	name, content string
}

func makeZIP(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for _, item := range entries {
		file, err := writer.CreateHeader(&zip.FileHeader{Name: item.name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(item.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestZIPReader(t *testing.T) {
	corrupt := makeZIP(t, entry{"first", "valid"}, entry{"second", "payload"})
	offset := bytes.Index(corrupt, []byte("payload"))
	if offset < 0 {
		t.Fatal("missing test payload")
	}
	corrupt[offset] ^= 1

	for _, tc := range []struct {
		name string
		data []byte
		want domain.ArchiveResult
	}{
		{"not a ZIP", []byte("broken"), domain.ArchiveInvalid},
		{"corrupt second file", corrupt, domain.ArchiveInvalid},
		{"no entries", makeZIP(t), domain.ArchiveEmpty},
		{"directory only", makeZIP(t, entry{"src/", ""}), domain.ArchiveEmpty},
		{"empty files", makeZIP(t, entry{"a", ""}, entry{"b", ""}), domain.ArchiveEmpty},
		{"README only", makeZIP(t, entry{"README.md", " "}), domain.ArchiveNonEmpty},
		{"mixed files", makeZIP(t, entry{"a", ""}, entry{"dir/b", "x"}), domain.ArchiveNonEmpty},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := (archive.ZIPReader{}).Inspect(tc.data); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEntryLimit(t *testing.T) {
	items := make([]entry, 1001)
	for i := range items {
		items[i] = entry{fmt.Sprint(i), "x"}
	}
	reader := archive.ZIPReader{}
	if got := reader.Inspect(makeZIP(t, items[:1000]...)); got != domain.ArchiveNonEmpty {
		t.Fatalf("archive at entry limit rejected: %v", got)
	}
	if got := reader.Inspect(makeZIP(t, items...)); got != domain.ArchiveLimitExceeded {
		t.Fatalf("expected entry limit error, got %v", got)
	}
}

func TestTotalUncompressedSizeLimit(t *testing.T) {
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	block := make([]byte, 1<<20)
	for _, name := range []string{"a", "b"} {
		file, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 26; i++ {
			if _, err := file.Write(block); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	reader := archive.ZIPReader{}
	if got := reader.Inspect(buf.Bytes()); got != domain.ArchiveLimitExceeded {
		t.Fatalf("expected cumulative size limit error, got %v", got)
	}
}
