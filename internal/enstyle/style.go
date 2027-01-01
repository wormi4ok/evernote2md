// Package enstyle reads formatting flags in Evernote style attributes.
package enstyle

import "strings"

// Enabled reports whether the given Evernote style flag is set to true.
func Enabled(style, flag string) bool {
	for declaration := range strings.SplitSeq(style, ";") {
		name, value, ok := strings.Cut(declaration, ":")
		name = strings.TrimSpace(name)
		if ok && (name == flag || name == "-"+flag) && strings.TrimSpace(value) == "true" {
			return true
		}
	}
	return false
}
