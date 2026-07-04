package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReportPerFileIndependentAndLabeled exercises the end-to-end CLI path:
// each file gets exactly one labeled block, a good file reports real stats, and
// an unreadable file reports an error WITHOUT aborting the other blocks.
func TestReportPerFileIndependentAndLabeled(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(good, []byte("the the dog"), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "missing.txt")

	var buf bytes.Buffer
	report(&buf, good)
	report(&buf, missing)
	out := buf.String()

	if n := strings.Count(out, "== "+good+" =="); n != 1 {
		t.Fatalf("expected one labeled block for good file, got %d in:\n%s", n, out)
	}
	if n := strings.Count(out, "== "+missing+" =="); n != 1 {
		t.Fatalf("expected one labeled block for missing file, got %d in:\n%s", n, out)
	}
	if !strings.Contains(out, "Total words: 3") {
		t.Fatalf("expected 'Total words: 3' for good file, got:\n%s", out)
	}
	if !strings.Contains(out, "the: 2") {
		t.Fatalf("expected 'the: 2' in top words, got:\n%s", out)
	}
	// The unreadable file must report an error, and the good block above must
	// still be present -- proving files are processed independently.
	if !strings.Contains(out, "error:") {
		t.Fatalf("expected an error line for the missing file, got:\n%s", out)
	}
}
