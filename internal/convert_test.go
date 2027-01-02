package internal_test

import (
	"bytes"
	"encoding/base64"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sergi/go-diff/diffmatchpatch"

	"github.com/wormi4ok/evernote2md/encoding/enex"
	"github.com/wormi4ok/evernote2md/encoding/markdown"
	"github.com/wormi4ok/evernote2md/internal"
)

var update = flag.Bool("update-golden-file", false, "Update golden file")

type testTemplate struct {
	name              string
	arg               *enex.Note
	want              *markdown.Note
	enableFrontMatter bool
	wantErr           bool
	markdownFile      string
}

const encodedImage = `R0lGODlhEAAQAPcAAAAAAAAAMwAAZgAAmQAAzAAA/wArAAArMwArZgArmQArzAAr/wBVAABVMwBVZgBVmQBVzABV/wCAAACAMwCAZgCAmQCAzACA/wCqAACqMwCqZgCqmQCqzACq/wDVAADVMwDVZgDVmQDVzADV/wD/AAD/MwD/ZgD/mQD/zAD//zMAADMAMzMAZjMAmTMAzDMA/zMrADMrMzMrZjMrmTMrzDMr/zNVADNVMzNVZjNVmTNVzDNV/zOAADOAMzOAZjOAmTOAzDOA/zOqADOqMzOqZjOqmTOqzDOq/zPVADPVMzPVZjPVmTPVzDPV/zP/ADP/MzP/ZjP/mTP/zDP//2YAAGYAM2YAZmYAmWYAzGYA/2YrAGYrM2YrZmYrmWYrzGYr/2ZVAGZVM2ZVZmZVmWZVzGZV/2aAAGaAM2aAZmaAmWaAzGaA/2aqAGaqM2aqZmaqmWaqzGaq/2bVAGbVM2bVZmbVmWbVzGbV/2b/AGb/M2b/Zmb/mWb/zGb//5kAAJkAM5kAZpkAmZkAzJkA/5krAJkrM5krZpkrmZkrzJkr/5lVAJlVM5lVZplVmZlVzJlV/5mAAJmAM5mAZpmAmZmAzJmA/5mqAJmqM5mqZpmqmZmqzJmq/5nVAJnVM5nVZpnVmZnVzJnV/5n/AJn/M5n/Zpn/mZn/zJn//8wAAMwAM8wAZswAmcwAzMwA/8wrAMwrM8wrZswrmcwrzMwr/8xVAMxVM8xVZsxVmcxVzMxV/8yAAMyAM8yAZsyAmcyAzMyA/8yqAMyqM8yqZsyqmcyqzMyq/8zVAMzVM8zVZszVmczVzMzV/8z/AMz/M8z/Zsz/mcz/zMz///8AAP8AM/8AZv8Amf8AzP8A//8rAP8rM/8rZv8rmf8rzP8r//9VAP9VM/9VZv9Vmf9VzP9V//+AAP+AM/+AZv+Amf+AzP+A//+qAP+qM/+qZv+qmf+qzP+q///VAP/VM//VZv/Vmf/VzP/V////AP//M///Zv//mf//zP///wAAAAAAAAAAAAAAACH5BAEAAPwALAAAAAAQABAAAAhuAPftg2PECEGDBQkKFFhwjZEgcIAcUWNkohGGcYAQ3GhQI8J9HxeKBAkxFEUgI0ciNBLnYsqFGoF0fLmQZcIjNBnGjJiT4sGWIGN2rAgnyEAjKBFabKkQpEIgTAtSVFPTYU6RM68K9KgVo0utAQEAOw==`

func TestConvert(t *testing.T) {
	image, _ := base64.StdEncoding.DecodeString(encodedImage)
	tests := []testTemplate{
		{
			name: "Happy path",
			arg: &enex.Note{
				Title:   "Test note",
				Content: goldenFile(t, "evernote.html"),
				Created: "20121202T112233Z",
				Updated: "20201220T223344Z",
				Tags:    []string{"tag1", "tag2"},
				Attributes: enex.NoteAttributes{
					Source:            "mobile.android",
					SourceApplication: "",
					Latitude:          "50.00000000000000",
					Longitude:         "30.00000000000000",
					Altitude:          "",
					Author:            "",
					SourceUrl:         "",
				},
				Resources: []enex.Resource{{
					ID:   "c9e6c70ea74388346ffa16ff8edbdf58",
					Mime: "image/png",
					Attributes: enex.Attributes{
						Filename: "1.jpg",
					},
					Data: enex.Data{
						Encoding: "base64",
						Content:  []byte(encodedImage),
					},
				}, {
					ID:   "90fdbde3hk91aff643883475tgh94bds1",
					Mime: "image/gif",
					Attributes: enex.Attributes{
						Filename: "1.jpg",
					},
					Data: enex.Data{
						Encoding: "base64",
						Content:  []byte(encodedImage),
					},
				}, {
					ID:   "1sdb49hgt574388346ffa19kh3edbdf09",
					Mime: "image/gif",
					Attributes: enex.Attributes{
						Filename: "complex?path=http://image.com/2.gif",
					},
					Data: enex.Data{
						Encoding: "base64",
						Content:  []byte(encodedImage),
					},
				}},
			},
			want: &markdown.Note{
				Content: []byte(""),
				CTime:   time.Date(2012, 12, 02, 11, 22, 33, 0, time.UTC),
				MTime:   time.Date(2020, 12, 20, 22, 33, 44, 0, time.UTC),
				Media: map[string]markdown.Resource{
					"c9e6c70ea74388346ffa16ff8edbdf58": {
						Name:    "1.jpg",
						Type:    "image",
						Content: image,
					},
					"90fdbde3hk91aff643883475tgh94bds1": {
						Name:    "1-1.jpg",
						Type:    "image",
						Content: image,
					},
					"1sdb49hgt574388346ffa19kh3edbdf09": {
						Name:    "complex_path=http-image-com-2.gif",
						Type:    "image",
						Content: image,
					},
				},
			},
			wantErr:           false,
			enableFrontMatter: false,
			markdownFile:      "golden.md",
		},
		{
			name: "FrontMatter",
			arg: &enex.Note{
				Title:   "Test \"note",
				Content: goldenFile(t, "evernote.html"),
				Created: "20121202T112233Z",
				Updated: "20201220T223344Z",
				Tags:    []string{"tag1", "tag2"},
				Attributes: enex.NoteAttributes{
					Source:            "mobile.android",
					SourceApplication: "",
					Latitude:          "50.00000000000000",
					Longitude:         "30.00000000000000",
					Altitude:          "",
					Author:            "",
					SourceUrl:         "",
				},
				Resources: []enex.Resource{{
					ID:   "c9e6c70ea74388346ffa16ff8edbdf58",
					Mime: "image/png",
					Attributes: enex.Attributes{
						Filename: "1.jpg",
					},
					Data: enex.Data{
						Encoding: "base64",
						Content:  []byte(encodedImage),
					},
				}, {
					ID:   "90fdbde3hk91aff643883475tgh94bds1",
					Mime: "image/gif",
					Attributes: enex.Attributes{
						Filename: "1.jpg",
					},
					Data: enex.Data{
						Encoding: "base64",
						Content:  []byte(encodedImage),
					},
				}, {
					ID:   "1sdb49hgt574388346ffa19kh3edbdf09",
					Mime: "image/gif",
					Attributes: enex.Attributes{
						Filename: "complex?path=http://image.com/2.gif",
					},
					Data: enex.Data{
						Encoding: "base64",
						Content:  []byte(encodedImage),
					},
				}},
			},
			want: &markdown.Note{
				Content: []byte(""),
				CTime:   time.Date(2012, 12, 02, 11, 22, 33, 0, time.UTC),
				MTime:   time.Date(2020, 12, 20, 22, 33, 44, 0, time.UTC),
				Media: map[string]markdown.Resource{
					"c9e6c70ea74388346ffa16ff8edbdf58": {
						Name:    "1.jpg",
						Type:    "image",
						Content: image,
					},
					"90fdbde3hk91aff643883475tgh94bds1": {
						Name:    "1-1.jpg",
						Type:    "image",
						Content: image,
					},
					"1sdb49hgt574388346ffa19kh3edbdf09": {
						Name:    "complex_path=http-image-com-2.gif",
						Type:    "image",
						Content: image,
					},
				},
			},
			wantErr:           false,
			enableFrontMatter: true,
			markdownFile:      "golden-frontmatter.md",
		},
	}
	for _, tt := range tests {
		c, _ := internal.NewConverter("", tt.enableFrontMatter, true, true)
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.Convert(tt.arg)
			if (err != nil) != tt.wantErr {
				t.Errorf("Convert() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if *update {
				if err := os.WriteFile(filepath.Join("testdata", tt.markdownFile), got.Content, 0644); err == nil {
					t.SkipNow()
				}
			}
			content := goldenFile(t, tt.markdownFile)
			tt.want.Content = content
			if got != nil && !reflect.DeepEqual(got, tt.want) {
				if !bytes.Equal(got.Content, tt.want.Content) {
					dmp := diffmatchpatch.New()
					diffs := dmp.DiffMain(string(tt.want.Content), string(got.Content), true)
					var buff bytes.Buffer
					for _, diff := range diffs {
						text := diff.Text

						switch diff.Type {
						case diffmatchpatch.DiffInsert:
							_, _ = buff.WriteString("<INS>")
							_, _ = buff.WriteString(text)
							_, _ = buff.WriteString("</INS>")
						case diffmatchpatch.DiffDelete:
							_, _ = buff.WriteString("<DEL>")
							_, _ = buff.WriteString(text)
							_, _ = buff.WriteString("</DEL>")
						case diffmatchpatch.DiffEqual:
							_, _ = buff.WriteString(text)
						}
					}
					t.Error(buff.String())
				} else {
					t.Errorf("Convert() = %s, want %+v", got.Media["c9e6c70ea74388346ffa16ff8edbdf58"].Content, tt.want)
				}
			}
		})
	}
}

// A quote in a tag should not end the single-quoted YAML string
func TestConvertQuoteInFrontMatterTag(t *testing.T) {
	c, _ := internal.NewConverter("", true, true, true)

	md, err := c.Convert(&enex.Note{
		Title:   "Test note",
		Content: []byte("<div>text</div>"),
		Created: "20121202T112233Z",
		Updated: "20201220T223344Z",
		Tags:    []string{"Bob's list", "work"},
	})
	if err != nil {
		t.Fatal(err)
	}

	want := "\ntags: [ 'Bob''s list', 'work' ]\n"
	if !bytes.Contains(md.Content, []byte(want)) {
		t.Errorf("Front matter should contain %q, got:\n%s", want, md.Content)
	}
}

// Attachments with the same filename should not overwrite each other
func TestConvertUniqueResourceNamesAcrossNotes(t *testing.T) {
	c, _ := internal.NewConverter("", false, true, true)

	saved := map[string]string{}
	for _, id := range []string{"c9e6c70ea74388346ffa16ff8edbdf58", "1sdb49hgt574388346ffa19kh3edbdf09"} {
		note := &enex.Note{
			Title:   "Note with " + id,
			Content: []byte(`<en-media type="image/png" hash="` + id + `"/>`),
			Resources: []enex.Resource{{
				ID:   id,
				Mime: "image/png",
				Attributes: enex.Attributes{
					Filename: "image.png",
				},
				Data: enex.Data{
					Encoding: "base64",
					Content:  []byte(encodedImage),
				},
			}},
		}

		got, err := c.Convert(note)
		if err != nil {
			t.Fatalf("Convert() error = %v", err)
		}

		name := got.Media[id].Name
		if previous, exist := saved[name]; exist {
			t.Errorf("Attachment %q of %q overwrites the one saved for %q", name, note.Title, previous)
		}
		saved[name] = note.Title

		if !bytes.Contains(got.Content, []byte("image/"+name)) {
			t.Errorf("Note %q does not link to its attachment %q", note.Title, name)
		}
	}
}

// Lines of a list item should stay in the same order as in the note
func TestConvertKeepsOrderOfListLines(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "List item with two lines",
			content: `<ul><li><div>first line</div><div>second line</div></li></ul>`,
			want:    "- first line\n    second line\n",
		},
		{
			name:    "Nested list",
			content: `<ul><li><div>parent</div><ul><li><div>child</div></li></ul></li></ul>`,
			want:    "- parent\n    - child\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := internal.NewConverter("", false, true, true)
			got, err := c.Convert(&enex.Note{Title: "Note", Content: []byte(tt.content), Created: "20121202T112233Z", Updated: "20201220T223344Z"})
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			want := "# Note\n\n" + tt.want
			if string(got.Content) != want {
				t.Errorf("Convert() = %q, want %q", got.Content, want)
			}
		})
	}
}

// Blank lines are a part of the code, but not of the text around it
func TestConvertBlankLinesInCode(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "Code block",
			content: `<div style="-en-codeblock:true"><div>a</div><div><br/></div><div><br/></div><div>b</div></div>`,
			want:    "```\na\n\n\nb\n```\n",
		},
		{
			name:    "Preformatted text",
			content: "<pre>a\n\n\nb</pre>",
			want:    "```\na\n\n\nb\n```\n",
		},
		{
			name:    "Code block with line breaks inside the lines",
			content: "<div style=\"-en-codeblock:true\"><div>a\r</div><div>\r</div><div>\r</div><div>b\r</div><div>c</div></div>",
			want:    "```\na\n\n\nb\nc\n```\n",
		},
		{
			name:    "Code block with nested lines",
			content: `<div style="-en-codeblock:true"><div><div><div>a</div></div></div><div><div><br/></div></div><div><div><br/></div></div><div><div>b</div></div></div>`,
			want:    "```\na\n\n\nb\n```\n",
		},
		{
			name:    "Nested code block",
			content: `<div style="-en-codeblock:true"><div style="-en-codeblock:true"><div>a</div><div>b</div></div></div>`,
			want:    "```\na\nb\n```\n",
		},
		{
			name:    "Code block in a list",
			content: "<ul><li><pre>a\n\n\nb</pre></li></ul>",
			want:    "- ```\n    a\n    b\n    ```\n",
		},
		{
			name:    "Text",
			content: `<div>a</div><div><br/></div><div><br/></div><div>b</div>`,
			want:    "a\n\nb\n",
		},
		{
			name:    "Typed fence",
			content: "<div>```</div><div>a</div><div><br/></div><div>b</div><div>```</div>",
			want:    "```\n\na\n\nb\n\n```\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := internal.NewConverter("", false, true, false)
			got, err := c.Convert(&enex.Note{Title: "Note", Content: []byte(tt.content), Created: "20121202T112233Z", Updated: "20201220T223344Z"})
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			want := "# Note\n\n" + tt.want
			if string(got.Content) != want {
				t.Errorf("Convert() = %q, want %q", got.Content, want)
			}
		})
	}
}

// A row of a Markdown table cannot span several lines
func TestConvertTableCellWithSeveralLines(t *testing.T) {
	const imageID = "c9e6c70ea74388346ffa16ff8edbdf58"
	tests := []struct {
		name string
		cell string
		want string
	}{
		{"One line", `<div>one</div>`, "one"},
		{"Lines", `<div>one</div><div>two</div><div>three</div>`, "one<br>two<br>three"},
		{"Line breaks", `<div>one<br/>two</div>`, "one<br>two"},
		{"Text before a line", `one<div>two</div>`, "one<br>two"},
		{"Empty lines", `<div><br/></div><div>one</div><div><br/></div><div>two</div><div><br/></div>`, "one<br>two"},
		{"Formatted lines", `<div>one <b>bold</b></div><div><span style="font-style: italic">two</span></div>`, "one **bold**<br>_two_"},
		{"Styled checkboxes", `<div style="--en-checked: true; color: gray">one</div><div style="--en-checked: false">two</div>`, "[x] one<br>[ ] two"},
		{"Checkboxes", `<div><en-todo checked="true"/>one</div><div><en-todo/>two</div>`, "[x] one<br>[ ] two"},
		{"Image", `<div><en-media type="image/png" hash="` + imageID + `"/></div><div>caption</div>`, "![image.png](image/image.png)<br>caption"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := internal.NewConverter("", false, true, true)
			got, err := c.Convert(&enex.Note{
				Title:   "Note",
				Content: []byte(`<table><tbody><tr><td>` + tt.cell + `</td><td><div>x</div></td></tr></tbody></table>`),
				Resources: []enex.Resource{{
					ID:         imageID,
					Mime:       "image/png",
					Attributes: enex.Attributes{Filename: "image.png"},
					Data:       enex.Data{Encoding: "base64", Content: []byte(encodedImage)},
				}},
			})
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			want := "# Note\n\n|" + tt.want + "|x|\n|" + strings.Repeat("-", len(tt.want)) + "|-|\n"
			if string(got.Content) != want {
				t.Errorf("Convert() = %q, want %q", got.Content, want)
			}
		})
	}
}

// The link to an attachment should lead to the saved file
func TestConvertAttachmentLinks(t *testing.T) {
	tests := []struct {
		name       string
		mime       string
		attributes enex.Attributes
		want       string
	}{
		{
			name:       "Plain name",
			mime:       "application/pdf",
			attributes: enex.Attributes{Filename: "report.pdf"},
			want:       "[report.pdf](./file/report.pdf)",
		},
		{
			name:       "Encoded space in a source URL",
			mime:       "image/png",
			attributes: enex.Attributes{SourceUrl: "https://example.com/my%20photo.png"},
			want:       "![my_photo.png](image/my_photo.png)",
		},
		{
			name:       "Percent sign",
			mime:       "application/pdf",
			attributes: enex.Attributes{Filename: "50%20off.pdf"},
			want:       "[50_20off.pdf](./file/50_20off.pdf)",
		},
		{
			name:       "Query in a source URL",
			mime:       "image/png",
			attributes: enex.Attributes{SourceUrl: "https://example.com/show?id"},
			want:       "![show_id.png](image/show_id.png)",
		},
		{
			name:       "Query after the extension in a source URL",
			mime:       "image/jpeg",
			attributes: enex.Attributes{SourceUrl: "https://example.com/photo.jpg?1699999999"},
			want:       "![photo-jpg_1699999999.jpg](image/photo-jpg_1699999999.jpg)",
		},
		{
			name:       "Hash",
			mime:       "application/pdf",
			attributes: enex.Attributes{Filename: "invoice#12.pdf"},
			want:       "[invoice_12.pdf](./file/invoice_12.pdf)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := internal.NewConverter("", false, true, false)
			got, err := c.Convert(&enex.Note{
				Title:   "Note",
				Content: []byte(`<div><en-media hash="1"/></div>`),
				Resources: []enex.Resource{{
					ID:         "1",
					Mime:       tt.mime,
					Attributes: tt.attributes,
					Data:       enex.Data{Encoding: "base64", Content: []byte(encodedImage)},
				}},
			})
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			want := "# Note\n\n" + tt.want + "\n"
			if string(got.Content) != want {
				t.Errorf("Convert() = %q, want %q", got.Content, want)
			}
		})
	}
}

// An attachment should be found by its hash, also when the export does not contain the hash
func TestConvertFindsAttachmentByHash(t *testing.T) {
	// MD5 of the content
	const imageHash, pdfHash = "13c9bea592733cd6dd5fbcc4e738ce99", "914240125319291c7cb7e712e419b254"
	const pdfNote = "# Note\n\n[report.pdf](./file/report.pdf)\n"

	tests := []struct {
		name    string
		imageID string
		hash    string
		want    string
	}{
		{"After an attachment with an identifier", imageHash, pdfHash, pdfNote},
		{"After an attachment without an identifier", "", pdfHash, pdfNote},
		{"Unknown hash", imageHash, "unknown", "# Note\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := internal.NewConverter("", false, true, false)
			got, err := c.Convert(&enex.Note{
				Title:   "Note",
				Content: []byte(`<div><en-media hash="` + tt.hash + `"/></div>`),
				Resources: []enex.Resource{{
					ID:         tt.imageID,
					Mime:       "image/png",
					Attributes: enex.Attributes{Filename: "scan.png"},
					Data:       enex.Data{Encoding: "base64", Content: []byte(encodedImage)},
				}, {
					Mime:       "application/pdf",
					Attributes: enex.Attributes{Filename: "report.pdf"},
					Data:       enex.Data{Encoding: "base64", Content: []byte("JVBERi0xLjQ=")},
				}},
			})
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			if string(got.Content) != tt.want {
				t.Errorf("Convert() = %q, want %q", got.Content, tt.want)
			}
		})
	}
}

// Attachments with the same content should all be saved
func TestConvertKeepsAttachmentsWithSameContent(t *testing.T) {
	c, _ := internal.NewConverter("", false, true, false)
	note := &enex.Note{
		Title:   "Note",
		Content: []byte(`<div><en-media hash="914240125319291c7cb7e712e419b254"/></div>`),
	}
	attachments := []struct{ name, content string }{
		{"other.pdf", "b3RoZXI="},
		{"report.pdf", "JVBERi0xLjQ="},
		{"copy.pdf", "JVBERi0xLjQ="},
		// The same as the position of an attachment
		{"0", "JVBERi0xLjQ="},
	}
	for _, a := range attachments {
		note.Resources = append(note.Resources, enex.Resource{
			Attributes: enex.Attributes{Filename: a.name},
			Data:       enex.Data{Encoding: "base64", Content: []byte(a.content)},
		})
	}

	got, err := c.Convert(note)
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}

	saved := map[string]bool{}
	for _, res := range got.Media {
		saved[res.Name] = true
	}
	for _, a := range attachments {
		if !saved[a.name] {
			t.Errorf("Attachment %q is lost", a.name)
		}
	}
}

// A note that failed to convert should not affect the notes after it
func TestConvertAfterFailedNote(t *testing.T) {
	c, _ := internal.NewConverter("", false, true, true)

	_, err := c.Convert(&enex.Note{
		Title:   "Damaged attachment",
		Content: []byte("<div>text</div>"),
		Resources: []enex.Resource{{
			Mime: "image/gif",
			Data: enex.Data{
				Encoding: "base64",
				Content:  []byte("R0lG!!!"),
			},
		}},
	})
	if err == nil {
		t.Fatal("Convert() should fail to decode the attachment")
	}

	got, err := c.Convert(&enex.Note{Title: "Next note", Content: []byte("<div>text</div>")})
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}

	want := "# Next note\n\ntext\n"
	if string(got.Content) != want {
		t.Errorf("Convert() = %q, want %q", got.Content, want)
	}
}

// A note can reference an attachment that is not in the export; converting
// it should keep the rest of the note instead of crashing.
func TestConvertMissingAttachment(t *testing.T) {
	c, _ := internal.NewConverter("", false, true, true)
	got, err := c.Convert(&enex.Note{
		Title:   "Note",
		Content: []byte(`<div>before</div><div><en-media type="image/png" hash="missing"/></div><div>after</div>`),
	})
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	if bytes.Contains(got.Content, []byte("EXTRA")) {
		t.Errorf("Convert() = %q, want no placeholder for the missing attachment", got.Content)
	}
	if !bytes.Contains(got.Content, []byte("before")) || !bytes.Contains(got.Content, []byte("after")) {
		t.Errorf("Convert() = %q, want the note text around the missing attachment", got.Content)
	}
}

func goldenFile(t *testing.T, filename string) []byte {
	golden := filepath.Join("testdata", filename)
	expected, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	return expected
}
