package internal

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/wormi4ok/evernote2md/encoding/enex"
	"github.com/wormi4ok/evernote2md/file"
)

var reImg = regexp.MustCompile(`^image/[\w]+`)

var reFileAndExt = regexp.MustCompile(`^(.*)(\.[\w\d]+)$`)

// Valid file name characters that break link resolution in Markdown
var reLinkChars = regexp.MustCompile(`[%#?]`)

var reBase64 = regexp.MustCompile(`^([A-Za-z0-9+/]{4})*([A-Za-z0-9+/]{3}=|[A-Za-z0-9+/]{2}==)?$`)

func decoder(d enex.Data) io.Reader {
	if d.Encoding == "base64" || isBase64Encoded(d.Content) {
		return base64.NewDecoder(base64.StdEncoding, bytes.NewReader(bytes.TrimSpace(d.Content)))
	}

	return bytes.NewReader(d.Content)
}

func isBase64Encoded(content []byte) bool {
	return reBase64.Match(content)
}

func isImage(mimeType string) bool {
	return reImg.MatchString(mimeType)
}

func name(r enex.Resource) (name string, extension string) {
	name = guessName(r)
	// Try to split a file into name and extension
	ff := reFileAndExt.FindStringSubmatch(name)
	if len(ff) < 2 {
		// Guess the extension by the mime type
		return baseName(name), guessExt(r.Mime)
	}

	// Return sanitized filename
	return baseName(ff[len(ff)-2]), ff[len(ff)-1]
}

// baseName makes a valid file name that is also safe to use in a Markdown link
func baseName(s string) string {
	return file.BaseName(reLinkChars.ReplaceAllString(s, "_"))
}

// guessName of the res with the following priority:
// 1. Filename attribute
// 2. SourceUrl attribute (but use ID when sourceUrl starts with "en-cache://")
// 3. ID of the res (hash)
// 4. File type as name
func guessName(r enex.Resource) string {
	switch {
	case r.Attributes.Filename != "":
		return r.Attributes.Filename
	case r.Attributes.SourceUrl != "":
		if !strings.HasPrefix(r.Attributes.SourceUrl, "en-cache://") {
			base := path.Base(r.Attributes.SourceUrl)
			if decoded, err := url.PathUnescape(base); err == nil {
				base = decoded
			}
			return strings.TrimSpace(base)
		}
		fallthrough
	default:
		if r.ID != "" {
			return r.ID
		}
		return r.Type
	}
}

var preferredExt = map[string]string{
	"image/jpeg": ".jpg",
}

func guessExt(mimeType string) string {
	if ext, ok := preferredExt[mimeType]; ok {
		return ext
	}

	ext, err := mime.ExtensionsByType(mimeType)
	if err != nil || len(ext) == 0 {
		return ""
	}
	return ext[0]
}
