package internal

import (
	"bytes"
	"crypto/md5"
	"errors"
	"fmt"
	"io"
	"log"
	"regexp"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/wormi4ok/evernote2md/encoding/enex"
	"github.com/wormi4ok/evernote2md/encoding/markdown"
)

const FrontMatterTemplate = `---
date: '{{.CTime}}'
updated_at: '{{.MTime}}'
title: {{ trim .Title | quote }}
{{- if .TagList }}
tags: [ {{ .TagList }} ]
{{- end -}}
{{- with .Attributes -}}
{{- if .SourceUrl }}
url: {{ trim .SourceUrl -}}
{{- end -}}
{{- if .Latitude }}
latitude: {{ .Latitude -}}
{{- end -}}
{{- if .Longitude }}
longitude: {{ .Longitude -}}
{{- end -}}
{{- if .Altitude }}
altitude: {{ .Altitude -}}
{{- end -}}
{{- if .Source }}
source: {{ trim .Source -}}
{{- end }}
{{- end }}

---

`

// Converter holds configuration options to control conversion
type Converter struct {
	TagTemplate         string
	EnableHighlights    bool
	EscapeSpecialChars  bool
	EnableFrontMatter   bool
	FrontMatterTemplate string

	// resourceNames tracks attachment names to keep them unique across all notes in the output directory
	resourceNames map[string]int

	// err holds an error during conversion
	// Every conversion step should check this field and skip execution if it is not empty
	err error
}

// NewConverter creates a Converter with valid tagTemplate
func NewConverter(tagTemplate string, enableFrontMatter, enableHighlights, escapeSpecialChars bool) (*Converter, error) {
	if tagTemplate == "" {
		tagTemplate = DefaultTagTemplate
	}

	if strings.Count(tagTemplate, tagToken) != 1 {
		return nil, errors.New("tag format should contain exactly one {{tag}} template variable")
	}

	return &Converter{
		TagTemplate:         tagTemplate,
		EnableHighlights:    enableHighlights,
		EscapeSpecialChars:  escapeSpecialChars,
		EnableFrontMatter:   enableFrontMatter,
		FrontMatterTemplate: FrontMatterTemplate,
		resourceNames:       map[string]int{},
	}, nil
}

// Convert an Evernote file to markdown
func (c *Converter) Convert(note *enex.Note) (*markdown.Note, error) {
	// A failed note should not affect the next one
	c.err = nil

	md := new(markdown.Note)
	md.Media = map[string]markdown.Resource{}

	c.mapResources(note, md)
	c.normalizeHTML(note, md, NewReplacerMedia(md.Media), &Code{}, &ExtraDiv{}, &TextFormatter{}, &EmptyAnchor{}, &NormalizeTodo{})
	c.toMarkdown(note, md)
	c.prependTags(note, md)
	c.prependTitle(note, md)
	c.trimSpaces(note, md)
	c.addDates(note, md)
	if c.EnableFrontMatter {
		c.addFrontMatter(note, md)
	}

	return md, c.err
}

func (c *Converter) mapResources(note *enex.Note, md *markdown.Note) {
	r := note.Resources
	unidentified := 0
	for i := range r {
		p, err := io.ReadAll(decoder(r[i].Data))
		if c.err = err; err != nil {
			return
		}

		rType := markdown.File
		if isImage(r[i].Mime) {
			rType = markdown.Image
		}
		name, ext := name(r[i])

		name = c.uniqueName(name, ext)

		mdr := markdown.Resource{
			Name:    name + ext,
			Type:    rType,
			Content: p,
		}

		// A note refers to an attachment by the MD5 of its content
		id := fmt.Sprintf("%x", md5.Sum(p))
		if !bytes.Contains(note.Content, []byte(id)) {
			id = r[i].ID
		}
		if id == "" {
			id = strconv.Itoa(unidentified)
			unidentified++
		}
		// Keep every file when attachments have the same content
		for _, taken := md.Media[id]; taken; _, taken = md.Media[id] {
			id += "/" + mdr.Name
		}
		md.Media[id] = mdr
	}
}

// uniqueName appends a counter to an attachment name that is already taken
func (c *Converter) uniqueName(name, ext string) string {
	index := strings.ToLower(name + ext)

	for {
		cnt, exist := c.resourceNames[index]
		if !exist {
			c.resourceNames[index] = 1
			return name
		}
		c.resourceNames[index] = cnt + 1
		name = fmt.Sprintf("%s-%d", name, cnt)
		index = strings.ToLower(name + ext)
	}
}

func (c *Converter) prependTitle(note *enex.Note, md *markdown.Note) {
	if c.err != nil {
		return
	}

	md.Content = append([]byte(fmt.Sprintf("# %s\n\n", note.Title)), md.Content...)
}

func (c *Converter) toMarkdown(note *enex.Note, md *markdown.Note) {
	if c.err != nil {
		return
	}
	var b bytes.Buffer
	err := markdown.Convert(&b, bytes.NewReader(note.Content), c.EnableHighlights, c.EscapeSpecialChars)
	if c.err = err; err != nil {
		return
	}

	md.Content = b.Bytes()
}

func (c *Converter) trimSpaces(_ *enex.Note, md *markdown.Note) {
	if c.err != nil {
		return
	}

	md.Content = regexp.MustCompile(`\n{3,}`).ReplaceAllLiteral(md.Content, []byte("\n\n"))
	md.Content = append(bytes.TrimRight(md.Content, "\n"), '\n')
}

func (c *Converter) addDates(note *enex.Note, md *markdown.Note) {
	if c.err != nil {
		return
	}

	md.CTime = convertEvernoteDate(note.Created)
	md.MTime = convertEvernoteDate(note.Updated)
}

const dateFrontMatterFormat = "2006-01-02 15:04:05 -0700"

func (c *Converter) addFrontMatter(note *enex.Note, md *markdown.Note) {
	var tags []string
	for _, t := range note.Tags {
		// A quote is doubled inside a single-quoted YAML string
		tags = append(tags, "'"+strings.ReplaceAll(t, "'", "''")+"'")
	}

	data := struct {
		CTime      string
		MTime      string
		Title      string
		Attributes enex.NoteAttributes
		TagList    string
	}{
		md.CTime.Format(dateFrontMatterFormat),
		md.MTime.Format(dateFrontMatterFormat),
		note.Title,
		note.Attributes,
		strings.Join(tags, ", "),
	}
	tmpl, err := template.New("frontMatter").Funcs(template.FuncMap{
		"trim": func(text string) string {
			return strings.TrimSpace(text)
		},
		"quote": func(text string) string {
			return fmt.Sprintf("%q", text)
		},
	}).Parse(c.FrontMatterTemplate)
	if err != nil {
		panic(err)
	}
	var b bytes.Buffer
	err = tmpl.Execute(&b, data)
	if err != nil {
		panic(err)
	}
	md.Content = append(b.Bytes(), md.Content...)
}

const evernoteDateFormat = "20060102T150405Z"

// 20180109T173725Z -> 2018-01-09T17:37:25Z
func convertEvernoteDate(evernoteDate string) time.Time {
	converted, err := time.Parse(evernoteDateFormat, evernoteDate)
	if err != nil {
		log.Printf("[DEBUG] Could not convert time /%s: %s, using today instead", evernoteDate, err.Error())
		converted = time.Now()
	}

	return converted
}
