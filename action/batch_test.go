package action

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestHelperProcess(t *testing.T) {
	if os.Getenv("HELPER_PROCESS") != "1" {
		return
	}
	directory, err := os.Getwd()
	if err != nil {
		os.Exit(2)
	}
	if filepath.Base(directory) == "fail" {
		fmt.Fprintln(os.Stderr, "intentional command failure")
		os.Exit(1)
	}
}

func TestRunInDirectoriesContinuesAfterFailure(t *testing.T) {
	root := t.TempDir()
	failed := filepath.Join(root, "fail")
	succeeded := filepath.Join(root, "success")
	if err := os.MkdirAll(failed, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(succeeded, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HELPER_PROCESS", "1")

	results := runInDirectories([]string{failed, succeeded}, os.Stdout, os.Args[0], "-test.run=TestHelperProcess")
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].Err == nil {
		t.Fatal("failed command was not recorded")
	}
	if results[1].Err != nil {
		t.Fatalf("second command did not run successfully: %v", results[1].Err)
	}
}
