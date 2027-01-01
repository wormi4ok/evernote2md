package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wormi4ok/evernote2md/internal"
)

const sampleFileWithBrokenNotes = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE en-export SYSTEM "http://xml.evernote.com/pub/evernote-export3.dtd">
<en-export>
<note><title>Good1</title><content><![CDATA[<?xml version="1.0"?><en-note><div>first body</div></en-note>]]></content><created>20200101T000000Z</created></note>
<note><title>BadContent</title><content><![CDATA[<?xml version="1.0"?><en-note><div>broken]]></content><created>20200101T000000Z</created></note>
<note><title>BadRecognition</title><content><![CDATA[<?xml version="1.0"?><en-note><div>second body</div><en-media type="image/png" hash="5d41402abc4b2a76b9719d911017c592"/></en-note>]]></content><created>20200101T000000Z</created><resource><data encoding="base64">aGVsbG8=</data><mime>image/png</mime><recognition><![CDATA[<?xml version="1.0"?><recoIndex objID="abc"]]></recognition><resource-attributes><file-name>scan.png</file-name></resource-attributes></resource></note>
<note><title>Good2</title><content><![CDATA[<?xml version="1.0"?><en-note><div>third body</div></en-note>]]></content><created>20200101T000000Z</created></note>
</en-export>
`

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

func Test_run_ConvertsNotesAfterBrokenOne(t *testing.T) {
	setLogLevel(false)
	tmpDir := tDir(t)
	input := filepath.Join(tmpDir, "export.enex")
	if err := os.WriteFile(input, []byte(sampleFileWithBrokenNotes), 0600); err != nil {
		t.Fatal(err)
	}
	files, _ := matchInput(input)
	output := newNoteFilesDir(tmpDir, false, false)
	converter, _ := internal.NewConverter("", true, false, true)
	if err := run(files, output, newSpinner(true), converter); err == nil {
		t.Error("run() error = nil, want an error because one note was skipped")
	}

	shouldExist(t, output.Path(), "Good1.md")
	shouldExist(t, output.Path(), "Good2.md")
	shouldExist(t, output.Path(), "image", "scan.png")
	note, err := os.ReadFile(filepath.Join(output.Path(), "BadRecognition.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(note), "scan.png") {
		t.Errorf("note does not link its attachment:\n%s", note)
	}
}
