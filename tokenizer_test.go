package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestEstimate(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Counts
	}{
		{"empty", "", Counts{}},
		{"words", "hello world\n", Counts{Bytes: 12, Tokens: 6, WordBytes: 10, SpaceBytes: 2}},
		{"punct", "abc!!!", Counts{Bytes: 6, Tokens: 4, WordBytes: 3, PunctBytes: 3}},
		{"single", "a b", Counts{Bytes: 3, Tokens: 3, WordBytes: 2, SpaceBytes: 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Estimate([]byte(test.input)); got != test.want {
				t.Fatalf("Estimate(%q) = %+v, want %+v", test.input, got, test.want)
			}
		})
	}
}

func TestEstimateOtherRun(t *testing.T) {
	got := Estimate([]byte("éé"))
	want := Counts{Bytes: 4, Tokens: 2, OtherBytes: 4}
	if got != want {
		t.Fatalf("Estimate non-ASCII = %+v, want %+v", got, want)
	}
}

func TestParseArgsFlagAfterPath(t *testing.T) {
	jsonOut, paths, help, err := parseArgs([]string{"corpus/", "--json"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if help {
		t.Fatal("parseArgs unexpectedly requested help")
	}
	if !jsonOut {
		t.Fatal("--json after path was not recognized")
	}
	if len(paths) != 1 || paths[0] != "corpus/" {
		t.Fatalf("paths = %#v, want [corpus/]", paths)
	}
}

func TestRunJSONReport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "access.log")
	if err := os.WriteFile(path, []byte("hello world\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{dir, "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit = %d, stderr = %s", code, stderr.String())
	}

	var report Report
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout.String())
	}
	if report.Total.Files != 1 || report.Total.Bytes != 12 || report.Total.Tokens != 6 {
		t.Fatalf("total = %+v", report.Total)
	}
	if len(report.Files) != 1 {
		t.Fatalf("files = %+v", report.Files)
	}
	if report.Files[0].Path != path {
		t.Fatalf("path = %q, want %q", report.Files[0].Path, path)
	}
}
