package file_test

import (
	"errors"
	"os"
	"path"
	"testing"
	"time"

	"github.com/wormi4ok/evernote2md/file"
)

func TestChangeFileTimes(t *testing.T) {
	now := time.Now().Add(-1 * time.Minute).Truncate(time.Second)
	dir := t.TempDir()
	if _, err := os.Create(path.Join(dir, "test.md")); err != nil {
		t.Fatal(err)
	}

	if err := file.ChangeFileTimes(dir, "test.md", now, now); err != nil {
		t.Fatal(err)
	}

	stat, err := os.Stat(path.Join(dir, "test.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := now
	if got := stat.ModTime(); got != want {
		t.Errorf("Modification time mismatch. want = %v ,got = %v", want, got)
	}
}

func TestChangeFileTimes_TimeZone(t *testing.T) {
	// A POSIX zone six hours east of UTC, needs no time zone database
	t.Setenv("TZ", "XXX-6")
	want := time.Date(2020, 12, 20, 22, 33, 47, 0, time.UTC)
	dir := t.TempDir()
	if _, err := os.Create(path.Join(dir, "test.md")); err != nil {
		t.Fatal(err)
	}

	if err := file.ChangeFileTimes(dir, "test.md", want, want); err != nil {
		t.Fatal(err)
	}

	stat, err := os.Stat(path.Join(dir, "test.md"))
	if err != nil {
		t.Fatal(err)
	}
	if got := stat.ModTime(); !got.Equal(want) {
		t.Errorf("Modification time mismatch. want = %v ,got = %v", want, got)
	}
}

func TestChangeFileTimes_NoFile(t *testing.T) {
	err := file.ChangeFileTimes(t.TempDir(), "not_exist.md", time.Now(), time.Now())
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}
