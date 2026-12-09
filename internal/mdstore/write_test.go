package mdstore

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFile must replace a record by rename, never by rewriting it in
// place: a reader that already opened the old file keeps the old content.
func TestWriteFileReplacesByRename(t *testing.T) {
	s := Open(t.TempDir())
	rel := filepath.Join("issues", "01KDYYYSM08C9CDRA20DXH61HN", "issue.md")
	if err := s.writeFile(rel, []byte("old")); err != nil {
		t.Fatal(err)
	}
	path := s.abs(rel)
	held := path + ".held"
	if err := os.Link(path, held); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	if err := s.writeFile(rel, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(held); string(b) != "old" {
		t.Fatalf("the old file was rewritten in place: %q", b)
	}
	if b, _ := os.ReadFile(path); string(b) != "new" {
		t.Fatalf("record = %q", b)
	}
}
