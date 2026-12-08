package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWithInputFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(path, []byte("roygbv\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"-input", path, "2"}, &out, &errOut); code != 0 {
		t.Fatalf("code = %d, stderr = %s", code, errOut.String())
	}
	for _, want := range []string{"Day 02", "Star 1 : 11", "Star 2 : 31"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("sortie sans %q :\n%s", want, out.String())
		}
	}
}

func TestRunBadArgs(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"abc"},
		{"0"},
		{"-all", "3"},
		{"-input", "x.txt", "1", "2"},
	} {
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != 2 {
			t.Errorf("run(%q) = %d, want 2", args, code)
		}
	}
}

func TestRunUnknownDay(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"99"}, &out, &errOut); code != 1 {
		t.Errorf("code = %d, want 1", code)
	}
}
