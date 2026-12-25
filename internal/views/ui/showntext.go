package ui

import (
	"fmt"
	"strings"
	"unicode"
)

// textPart is a piece of a text somebody else wrote: the text itself, or, with a
// Mark, a sign in place of a character that wouldn't show.
type textPart struct {
	Text string
	// Mark names the character the sign stands for; empty for the text itself.
	Mark string
}

// brailleBlank is the braille character without dots: it counts as a symbol and
// shows as nothing.
const brailleBlank = '\u2800'

// shownText splits a text the owner signs into lines that show all it holds
// (approval.proto): blanks at the ends of a line or in a row, tabs, empty lines and
// characters that show as nothing each get a sign. The page isolates each line by
// direction, so none turns what is beside it around.
func shownText(text string) [][]textPart {
	lines := strings.Split(text, "\n")
	out := make([][]textPart, 0, len(lines))
	for _, l := range lines {
		out = append(out, shownLine([]rune(l)))
	}
	return out
}

// shownID splits an ID, or another text of one line, into parts that show all it
// holds, as shownText does: a line break in it gets a sign too.
func shownID(id string) []textPart { return shownLine([]rune(id)) }

// maxMarks is how many combining marks in a row show by themselves, as many as the
// core lets a content have. Those after them would pile up over the lines around.
const maxMarks = 4

// shownLine returns one line of a text in parts.
func shownLine(line []rune) []textPart {
	if len(line) == 0 {
		return []textPart{{Text: "(empty line)", Mark: "empty line"}}
	}
	var parts []textPart
	plain, marks := 0, 0
	for i, r := range line {
		marks++
		if !unicode.In(r, unicode.Mn, unicode.Mc) {
			marks = 0
		}
		sign := signOf(line, i, r)
		if sign.Mark == "" && marks > maxMarks {
			sign = codeSign(r)
		}
		if sign.Mark == "" {
			continue
		}
		if plain < i {
			parts = append(parts, textPart{Text: string(line[plain:i])})
		}
		parts, plain = append(parts, sign), i+1
	}
	if plain < len(line) {
		parts = append(parts, textPart{Text: string(line[plain:])})
	}
	return parts
}

// signOf returns the sign that stands for r, the character at i of line; an empty
// part when r shows by itself.
func signOf(line []rune, i int, r rune) textPart {
	switch {
	case r == ' ' && (i == 0 || i == len(line)-1 || line[i-1] == ' ' || line[i+1] == ' '):
		return textPart{Text: "·", Mark: "space"}
	case r == '\t':
		return textPart{Text: "→", Mark: "tab"}
	case r != ' ' && unseen(r):
		return codeSign(r)
	}
	return textPart{}
}

// codeSign is the sign that names r by its code.
func codeSign(r rune) textPart {
	code := fmt.Sprintf("U+%04X", r)
	return textPart{Text: code, Mark: "character " + code}
}

// isOverlay reports whether r is a mark that strikes through the character before
// it, as the core's own isOverlay does (internal/identity/approval.go), which a test
// compares.
func isOverlay(r rune) bool {
	return r >= '\u0334' && r <= '\u0338' || r >= '\u20d2' && r <= '\u20d3' || r >= '\u20d8' && r <= '\u20da' ||
		r >= '\u20e5' && r <= '\u20e6' || r >= '\u20ea' && r <= '\u20eb'
}

// unseen reports whether r shows as nothing, as a blank, or turns or covers what is
// around it.
func unseen(r rune) bool {
	return !unicode.IsGraphic(r) || isOverlay(r) || r == brailleBlank || r == unicode.ReplacementChar ||
		unicode.In(r, unicode.Zs, unicode.Me, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}
