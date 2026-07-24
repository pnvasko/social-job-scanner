package common

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

var caseFolder = cases.Fold()

func HybridNormalize(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	s = norm.NFKC.String(s)
	s = caseFolder.String(s)

	// Prevent important technology names from collapsing.
	s = normalizeTechnologyTokens(s)

	runes := []rune(s)
	out := make([]rune, 0, len(runes))
	spacePending := false

	emitSpace := func() {
		if len(out) > 0 {
			spacePending = true
		}
	}

	emitRune := func(r rune) {
		if spacePending && len(out) > 0 {
			out = append(out, ' ')
		}

		out = append(out, r)
		spacePending = false
	}

	for i, r := range runes {
		switch {
		case unicode.IsSpace(r):
			emitSpace()

		case unicode.IsControl(r), unicode.In(r, unicode.Cf):
			// Treat invisible formatting characters as boundaries.
			emitSpace()

		case isWordApostrophe(r):
			previousIsLetter :=
				i > 0 && unicode.IsLetter(runes[i-1])

			nextIsLetter :=
				i+1 < len(runes) && unicode.IsLetter(runes[i+1])

			if previousIsLetter && nextIsLetter {
				// Canonicalize curly and straight apostrophes.
				emitRune('\'')
			}

		case isSeparatorPunct(r):
			emitSpace()

		default:
			emitRune(r)
		}
	}

	return string(out)
}

var technologyReplacer = strings.NewReplacer(
	"c++", " cpp ",
	"c#", " csharp ",
	"f#", " fsharp ",
	".net", " dotnet ",
)

func normalizeTechnologyTokens(s string) string {
	return technologyReplacer.Replace(s)
}

func isSeparatorPunct(r rune) bool {
	return unicode.IsPunct(r) || unicode.IsSymbol(r)
}

func isWordApostrophe(r rune) bool {
	return r == '\'' || r == '’'
}
