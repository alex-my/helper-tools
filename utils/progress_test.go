package utils

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestProgressHandlesCompletionAndFailure(t *testing.T) {
	var output bytes.Buffer
	progress := NewProgress(2, &output)
	progress.Update("one", nil)
	progress.Update("two", errors.New("failed"))
	progress.Finish()
	text := output.String()
	if !strings.Contains(text, "2/2") || !strings.Contains(text, "ok:1 failed:1") {
		t.Fatalf("unexpected progress output: %q", text)
	}
}

func TestProgressHandlesEmptyBatch(t *testing.T) {
	var output bytes.Buffer
	progress := NewProgress(0, &output)
	progress.Update("none", nil)
	progress.Finish()
	if output.Len() != 0 {
		t.Fatalf("empty progress wrote output: %q", output.String())
	}
}
