package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunLoadsCommits(t *testing.T) {
	directory := t.TempDir()
	runTestGit(t, "init", "-q", directory)

	for _, message := range []string{"First", "Second"} {
		runTestGit(
			t,
			"-C", directory,
			"-c", "user.name=Test Author",
			"-c", "user.email=test@example.invalid",
			"-c", "commit.gpgsign=false",
			"commit", "--allow-empty", "-q", "-m", message,
		)
	}

	tests := []struct {
		name       string
		args       []string
		wantOutput string
	}{
		{"default limit", []string{directory}, "Loaded commits: 2\n"},
		{"limited", []string{"--max-count=1", directory}, "Loaded commits: 1\n"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(test.args, &stdout, &stderr)

			if code != 0 {
				t.Fatalf("exit code = %d; want 0; stderr: %s", code, stderr.String())
			}
			if !strings.Contains(stdout.String(), test.wantOutput) {
				t.Errorf("stdout = %q; want it to contain %q", stdout.String(), test.wantOutput)
			}
			if stderr.Len() != 0 {
				t.Errorf("unexpected stderr: %s", stderr.String())
			}
		})
	}
}

func TestRunErrors(t *testing.T) {
	directory := t.TempDir()
	missingPath := filepath.Join(directory, "missing")

	tests := []struct {
		name        string
		args        []string
		wantCode    int
		wantMessage string
	}{
		{"zero count", []string{"--max-count=0"}, 2, "must be a positive integer"},
		{"negative count", []string{"--max-count=-1"}, 2, "must be a positive integer"},
		{"invalid count", []string{"--max-count=abc"}, 2, "invalid value"},
		{"unknown flag", []string{"--unknown"}, 2, "flag provided but not defined"},
		{"extra paths", []string{"first", "second"}, 2, "expected at most one repository"},
		{"missing path", []string{missingPath}, 1, "Repository path error:"},
		{"non-git directory", []string{directory}, 1, "Could not load Git log:"},
		{"zero top", []string{"--top=0"}, 2, "--top must be a positive integer"},
		{"negative top", []string{"--top=-1"}, 2, "--top must be a positive integer"},
		{"invalid top", []string{"--top=abc"}, 2, "invalid value"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(test.args, &stdout, &stderr)

			if code != test.wantCode {
				t.Errorf("exit code = %d; want %d", code, test.wantCode)
			}
			if !strings.Contains(stderr.String(), test.wantMessage) {
				t.Errorf("stderr = %q; want %q", stderr.String(), test.wantMessage)
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %s", stdout.String())
			}
		})
	}
}

func TestRunContributorBreakdown(t *testing.T) {
	directory := t.TempDir()
	runTestGit(t, "init", "-q", directory)

	for _, author := range []string{"Alex", "Alex", "Bob"} {
		runTestGit(
			t, "-C", directory,
			"-c", "user.name="+author,
			"-c", "user.email=test@example.invalid",
			"-c", "commit.gpgsign=false",
			"commit", "--allow-empty", "-q", "-m", "Commit",
		)
	}

	tests := []struct {
		name      string
		args      []string
		wantNames string
	}{
		{"all authors", []string{directory}, "Alex,Bob"},
		{"top one", []string{"--top=1", directory}, "Alex"},
		{"large limit", []string{"--top=10", directory}, "Alex,Bob"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(test.args, &stdout, &stderr)
			if code != 0 {
				t.Fatalf("exit code = %d; stderr: %s", code, stderr.String())
			}
			if !strings.Contains(stdout.String(), "Loaded commits: 3\n") {
				t.Errorf("missing loaded count: %q", stdout.String())
			}

			var names []string
			for _, line := range strings.Split(stdout.String(), "\n") {
				fields := strings.Fields(line)
				if len(fields) < 3 || (fields[0] != "Alex" && fields[0] != "Bob") {
					continue
				}
				names = append(names, fields[0])
				if fields[0] == "Alex" && (fields[1] != "2" || fields[2] != "66.67%") {
					t.Errorf("unexpected Alex row: %q", line)
				}
				if fields[0] == "Bob" && (fields[1] != "1" || fields[2] != "33.33%") {
					t.Errorf("unexpected Bob row: %q", line)
				}
			}
			if strings.Join(names, ",") != test.wantNames {
				t.Errorf("authors = %v; want %s", names, test.wantNames)
			}
		})
	}
}
