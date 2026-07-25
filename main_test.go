package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCountsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sshd_config")
	body := "Port 22\nPermitRootLogin no\nPort 2222\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write sample: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--top", "2", path}, strings.NewReader(""), &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "port") || !strings.Contains(output, "words\t6") {
		t.Fatalf("unexpected report: %q", output)
	}
}

func TestRunReadsStdin(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--unique", "-"}, strings.NewReader("alpha beta alpha"), &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
	}
	if got := stdout.String(); got != "unique\t2\n" {
		t.Fatalf("output = %q, want unique total", got)
	}
}

func TestRunUsageErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "no file"},
		{name: "negative top", args: []string{"--top", "-1", "-"}},
		{name: "zero min len", args: []string{"--min-len", "0", "-"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tc.args, strings.NewReader(""), &stdout, &stderr); code != exitUsage {
				t.Fatalf("exit = %d, want %d", code, exitUsage)
			}
			if stderr.Len() == 0 {
				t.Fatal("expected a message on stderr")
			}
		})
	}
}

func TestRunMissingFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	path := filepath.Join(t.TempDir(), "absent.txt")
	if code := run([]string{path}, strings.NewReader(""), &stdout, &stderr); code != exitError {
		t.Fatalf("exit = %d, want %d", code, exitError)
	}
}
