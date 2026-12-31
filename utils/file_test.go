package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListDirsFindsMarkersAndHonorsDepth(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "one", "repo")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	worktree := filepath.Join(root, "two", "worktree")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: x"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := ListDirs(root, ".git", 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d repositories, want 2: %v", len(got), got)
	}

	got, err = ListDirs(root, ".git", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %d repositories at depth 1, want 0", len(got))
	}
}
