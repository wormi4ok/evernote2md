package enex_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/wormi4ok/evernote2md/encoding/enex"
)

const streamWithBadNotes = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE en-export SYSTEM "http://xml.evernote.com/pub/evernote-export3.dtd">
<en-export>
<note><title>Good1</title><content><![CDATA[<?xml version="1.0"?><en-note><div>one</div></en-note>]]></content><created>20200101T000000Z</created></note>
<note><title>BadContent</title><content><![CDATA[<?xml version="1.0"?><en-note><div>broken]]></content><created>20200101T000000Z</created></note>
<note><title>BadRecognition</title><content><![CDATA[<?xml version="1.0"?><en-note><div>two</div></en-note>]]></content><created>20200101T000000Z</created><resource><data encoding="base64">aGVsbG8=</data><mime>image/png</mime><recognition><![CDATA[<?xml version="1.0"?><recoIndex objID="abc"]]></recognition></resource></note>
<note><title>Good2</title><content><![CDATA[<?xml version="1.0"?><en-note><div>three</div></en-note>]]></content><created>20200101T000000Z</created></note>
</en-export>
`

func TestStreamDecoderContinuesAfterBadNote(t *testing.T) {
	d, err := enex.NewStreamDecoder(strings.NewReader(streamWithBadNotes))
	if err != nil {
		t.Fatalf("NewStreamDecoder: %s", err)
	}
	next := func() (enex.Note, error) {
		var n enex.Note
		err := d.Next(&n)
		return n, err
	}
	n, err := next()
	if err != nil || n.Title != "Good1" {
		t.Fatalf("first note: title %q, err %v", n.Title, err)
	}
	for _, want := range []string{"BadContent", "BadRecognition"} {
		n, err := next()
		var noteErr *enex.NoteError
		if !errors.As(err, &noteErr) {
			t.Fatalf("note %q: err %v, want a *enex.NoteError", want, err)
		}
		if n.Title != want {
			t.Fatalf("bad note title %q, want %q", n.Title, want)
		}
	}
	n, err = next()
	if err != nil || n.Title != "Good2" {
		t.Fatalf("note after the bad ones: title %q, err %v", n.Title, err)
	}
	if _, err := next(); !errors.Is(err, io.EOF) {
		t.Fatalf("after the last note: err %v, want io.EOF", err)
	}
}
