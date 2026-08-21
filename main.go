package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type FileCount struct {
	Path string `json:"path"`
	Counts
}

type Total struct {
	Files  int `json:"files"`
	Bytes  int `json:"bytes"`
	Tokens int `json:"tokens"`
}

type Report struct {
	Files []FileCount `json:"files"`
	Total Total       `json:"total"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	jsonOut, paths, help, err := parseArgs(args)
	if help {
		fmt.Fprintln(stderr, "usage: tokcount [--json] PATH...")
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "tokcount: %v\n", err)
		fmt.Fprintln(stderr, "usage: tokcount [--json] PATH...")
		return 2
	}

	files, err := collect(paths)
	if err != nil {
		fmt.Fprintf(stderr, "tokcount: %v\n", err)
		return 1
	}
	report := buildReport(files)

	if jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			fmt.Fprintf(stderr, "tokcount: %v\n", err)
			return 1
		}
		return 0
	}

	writeTable(stdout, report)
	return 0
}

func parseArgs(args []string) (bool, []string, bool, error) {
	jsonOut := false
	paths := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--json", "-json":
			jsonOut = true
		case "--help", "-h":
			return false, nil, true, nil
		case "--":
			paths = append(paths, args[i+1:]...)
			i = len(args)
		default:
			if strings.HasPrefix(arg, "-") {
				return false, nil, false, fmt.Errorf("unknown flag %q", arg)
			}
			paths = append(paths, arg)
		}
	}
	if len(paths) == 0 {
		return false, nil, false, fmt.Errorf("no paths given")
	}
	return jsonOut, paths, false, nil
}

func collect(paths []string) ([]FileCount, error) {
	seen := make(map[string]FileCount)
	for _, root := range paths {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("%s: not a regular file or directory", root)
			}
			if err := addFile(seen, root); err != nil {
				return nil, err
			}
			continue
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || !d.Type().IsRegular() {
				return nil
			}
			return addFile(seen, path)
		})
		if err != nil {
			return nil, err
		}
	}
	files := make([]FileCount, 0, len(seen))
	for _, file := range seen {
		files = append(files, file)
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].Path < files[j].Path
	})
	return files, nil
}

func addFile(seen map[string]FileCount, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	key := filepath.Clean(path)
	seen[key] = FileCount{Path: key, Counts: Estimate(data)}
	return nil
}

func buildReport(files []FileCount) Report {
	report := Report{Files: files}
	report.Total.Files = len(files)
	for _, file := range files {
		report.Total.Bytes += file.Bytes
		report.Total.Tokens += file.Tokens
	}
	return report
}

func writeTable(w io.Writer, report Report) {
	fmt.Fprintf(w, "%-48s %10s %10s\n", "path", "bytes", "tokens")
	for _, file := range report.Files {
		fmt.Fprintf(w, "%-48s %10d %10d\n", file.Path, file.Bytes, file.Tokens)
	}
	fmt.Fprintf(w, "%-48s %10d %10d\n", "total", report.Total.Bytes, report.Total.Tokens)
}
