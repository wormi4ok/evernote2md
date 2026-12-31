package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wormi4ok/evernote2md/internal"
)

const sampleFileWithBadNote = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE en-export SYSTEM "http://xml.evernote.com/pub/evernote-export3.dtd">
<en-export>
<note><title>Good1</title><content><![CDATA[<?xml version="1.0"?><en-note><div>first body</div></en-note>]]></content><created>20200101T000000Z</created></note>
<note><title>Bad</title><content><![CDATA[<?xml version="1.0"?><en-note><div>broken]]></content><created>20200101T000000Z</created></note>
<note><title>Good2</title><content><![CDATA[<?xml version="1.0"?><en-note><div>second body</div></en-note>]]></content><created>20200101T000000Z</created></note>
</en-export>
`

func Test_run_ConvertsNotesAfterBadOne(t *testing.T) {
	setLogLevel(false)
	tmpDir := tDir(t)
	input := filepath.FromSlash(tmpDir + "/export.enex")
	if err := os.WriteFile(input, []byte(sampleFileWithBadNote), 0600); err != nil {
		t.Fatal(err)
	}
	files, _ := matchInput(input)
	output := newNoteFilesDir(tmpDir, false, false)
	converter, _ := internal.NewConverter("", true, false, true)
	err := run(files, output, newSpinner(true), converter)
	if err == nil {
		t.Error("run() error = nil, want an error because one note was skipped")
	}
	for _, name := range []string{"Good1.md", "Good2.md"} {
		if _, err := os.Stat(filepath.Join(output.Path(), name)); err != nil {
			t.Errorf("%s was not created: %s", name, err)
		}
	}
}
