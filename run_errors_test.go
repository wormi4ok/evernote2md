package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var packageDir = func() string {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return dir
}()

func TestCLIExitsNonzeroAfterSaveFailure(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "evernote2md")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = packageDir
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}

	dir := t.TempDir()
	input := filepath.Join(dir, "export.enex")
	if err := os.WriteFile(input, []byte(sampleFile), 0600); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "notes")
	if err := os.MkdirAll(filepath.Join(output, "Test.md"), 0755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(binary, "--debug", "--resetTimestamps", input, output)
	cmd.Dir = dir
	combined, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("command exited 0 after the note save failed:\n%s", combined)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("command error = %v, want an exit error:\n%s", err, combined)
	}
	if !strings.Contains(string(combined), "Failed to save note") {
		t.Errorf("command output does not report the save failure:\n%s", combined)
	}
}
