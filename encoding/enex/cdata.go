package enex

import (
	"bytes"
	"errors"
	"io"
	"strings"
)

// detectNestedCDATA reads the first 8KB to check for nested or malformed CDATA.
// Returns whether fixing is needed, and a reader that includes all data.
func detectNestedCDATA(r io.Reader) (bool, io.Reader, error) {
	const scanSize = 8192
	var buf bytes.Buffer
	limited := io.LimitReader(r, scanSize)
	tee := io.TeeReader(limited, &buf)

	chunk, err := io.ReadAll(tee)
	if err != nil && !errors.Is(err, io.EOF) {
		return false, nil, err
	}
	needsFix := hasNestedCDATA(string(chunk))
	return needsFix, io.MultiReader(&buf, r), nil
}

// hasNestedCDATA returns true if the input has unbalanced CDATA tags
// or any CDATA section contains another CDATA opening tag.
func hasNestedCDATA(input string) bool {
	openingTags := strings.Count(input, "<![CDATA[")
	closingTags := strings.Count(input, "]]>")
	if openingTags > 1 && openingTags != closingTags {
		return true
	}
	// Check every CDATA section in the scanned part, not only the first one:
	// a nested section in a later note must trigger the fix as well.
	rest := input
	for {
		cdataStart := strings.Index(rest, "<![CDATA[")
		if cdataStart == -1 {
			return false
		}
		remaining := rest[cdataStart+9:]
		cdataEnd := strings.Index(remaining, "]]>")
		if cdataEnd == -1 {
			return false
		}
		if strings.Contains(remaining[:cdataEnd], "<![CDATA[") {
			return true
		}
		rest = remaining[cdataEnd+3:]
	}
}

// removeNestedCDATA removes the CDATA tags that are inside another CDATA section.
// Evernote sometimes produces nested CDATA, which is invalid XML.
func removeNestedCDATA(input string) string {
	const openingTag, closingTag = "<![CDATA[", "]]>"
	var output strings.Builder
	depth := 0
	for {
		opening := strings.Index(input, openingTag)
		closing := strings.Index(input, closingTag)
		switch {
		case opening >= 0 && (closing < 0 || opening < closing):
			output.WriteString(input[:opening])
			if depth == 0 {
				output.WriteString(openingTag)
			}
			depth++
			input = input[opening+len(openingTag):]
		case closing >= 0:
			output.WriteString(input[:closing])
			if depth <= 1 {
				output.WriteString(closingTag)
			}
			depth = max(depth-1, 0)
			input = input[closing+len(closingTag):]
		default:
			output.WriteString(input)
			return output.String()
		}
	}
}
