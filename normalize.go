package main

import (
	"strings"
	"unicode"
)

// normalizeText trims whitespace and collapses multiple spaces/newlines into a
// single space.
func normalizeText(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	lastSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteRune(' ')
				lastSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastSpace = false
	}
	return strings.TrimSpace(b.String())
}

// normalizeField is a generic cleanup helper for metadata columns.
func normalizeField(s string) string {
	s = normalizeText(s)
	return strings.Trim(s, ",")
}

// isSectionHeader returns true for lines that look like grouping headers,
// e.g. "For the stuffing:", "To garnish:".
func isSectionHeader(s string) bool {
	s = strings.TrimSpace(s)
	if !strings.HasSuffix(s, ":") {
		return false
	}
	s = strings.TrimSuffix(s, ":")
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && r != ' ' && r != '&' && r != '-' {
			return false
		}
	}
	return true
}
