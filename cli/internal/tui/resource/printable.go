package resource

import (
	"slices"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

// Much of what the console shows was written by strangers: display names,
// room topics, report reasons, log lines quoting requests. A terminal acts on
// the escape sequences in what it is given, and one newline in a cell pushes
// the whole layout down, so text from the server passes through here first.

// Line is s as one printable line: escape sequences are dropped, and line
// breaks and other control characters become spaces.
func Line(s string) string {
	if !strings.ContainsFunc(s, unprintable) {
		return s
	}

	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unprintable(r) {
			return ' '
		}
		return r
	}, strip(s)))
}

// Lines is s with its line breaks kept and the rest made printable.
func Lines(s string) string {
	if !strings.ContainsFunc(s, unprintable) {
		return s
	}

	s = strings.ReplaceAll(strip(s), "\r\n", "\n")

	return strings.Map(func(r rune) rune {
		if unprintable(r) && r != '\n' {
			return ' '
		}
		return r
	}, s)
}

func strip(s string) string { return ansi.Strip(s) }

// unprintable is a control character, or one that reorders the text around
// it so that a name reads as something it is not.
func unprintable(r rune) bool {
	return unicode.IsControl(r) || (r >= '\u202a' && r <= '\u202e') || (r >= '\u2066' && r <= '\u2069')
}

// Printable is the row with every cell and detail as one printable line. Ref
// is left alone, since it names the record to the server.
func (r Row) Printable() Row {
	r.Cells = slices.Clone(r.Cells)
	for i := range r.Cells {
		r.Cells[i] = Line(r.Cells[i])
	}

	r.Detail = slices.Clone(r.Detail)
	for i := range r.Detail {
		r.Detail[i].Value = Line(r.Detail[i].Value)
	}

	return r
}
