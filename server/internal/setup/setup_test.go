package setup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallWorkspaceZipPreservesUserStudies(t *testing.T) {
	zipPath := filepath.Join("..", "..", "..", WorkspaceArchiveName)
	if _, err := os.Stat(zipPath); err != nil {
		t.Skipf("workspace zip not present at %s: %v", zipPath, err)
	}
	dest := t.TempDir()
	studyDir := filepath.Join(dest, "studies")
	if err := os.MkdirAll(studyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	userStudy := filepath.Join(studyDir, "my_note.md")
	if err := os.WriteFile(userStudy, []byte("# My Personal Study\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := InstallWorkspaceZip(zipPath, dest); err != nil {
		t.Fatalf("InstallWorkspaceZip failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dest, "AGENTS.md")); err != nil {
		t.Fatalf("expected AGENTS.md to be unpacked: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, ".agents", "skills", "bible", "bible_retriever.py")); err != nil {
		t.Fatalf("expected bible_retriever.py to be unpacked: %v", err)
	}
	got, err := os.ReadFile(userStudy)
	if err != nil {
		t.Fatalf("expected user study to remain: %v", err)
	}
	if string(got) != "# My Personal Study\n" {
		t.Fatalf("user study was unexpectedly modified: %q", string(got))
	}
}
