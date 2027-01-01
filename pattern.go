package openapi

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"regexp"
	"regexp/syntax"
	"strconv"
	"strings"
)

// patternMarshal writes re in ECMA-262 syntax, the dialect of a Schema's "pattern".
func patternMarshal(enc *jsontext.Encoder, re *regexp.Regexp) error {
	return enc.WriteToken(jsontext.String(re2ToECMA(re.String())))
}

// readPattern sets s's pattern to p, an ECMA-262 regular expression, compiled with Go's regexp (RE2) once the escapes
// RE2 spells differently are translated. One that only RE2 refuses, as with a lookbehind, is valid all the same, so it
// is kept as written among the extensions. One that is no ECMA-262 pattern either is an error.
//
// See https://json-schema.org/draft/2020-12/json-schema-core#section-6.4.
func (s *Schema) readPattern(p string) error {
	re, err := regexp.Compile(ecmaToRE2(p))
	if err == nil {
		s.Pattern = re
		return nil
	}

	if _, ecmaErr := syntax.Parse(reToken.ReplaceAllStringFunc(ecmaToRE2(p), standIn), syntax.Perl); ecmaErr != nil {
		return err
	}

	s.setUncompiledPattern(p)

	return nil
}

// escape matches an escape, whole where more than one character follows the backslash.
const escape = `\\(?:[1-9][0-9]*|k<[^>]+>|c[A-Za-z]|[ux]\{[0-9A-Fa-f]+\}|[pP]\{\w+(?:=\w+)?\}|(?s:.))`

var (
	reEscape = regexp.MustCompile(escape)

	// reToken matches what may be ECMA-262's alone, and every escape and class, so that nothing within one is taken for it.
	reToken = regexp.MustCompile(escape +
		`|\[\^?\]` + // the class of nothing, or of anything
		`|\[(?:\\(?s:.)|[^\\\]])*\]` + // any other class
		`|\(\?<?[=!]` + // lookahead and lookbehind
		`|\{[0-9]+(?:,[0-9]*)?\}`) // a count, which RE2 caps at 1000
)

// standIn replaces what reToken matches by something RE2 knows that may stand in the same place, if it is ECMA-262's
// alone, so that RE2 can check the rest of the pattern.
func standIn(tkn string) string {
	switch {
	case tkn == "[]" || tkn == "[^]":
		return "a"
	case tkn[0] == '[':
		return reEscape.ReplaceAllStringFunc(strings.ReplaceAll(tkn, `\b`, "a"), standIn) // \b is a backspace here
	case tkn[0] == '(':
		return "(?:"
	case tkn[0] == '{':
		if lo, hi, _ := strings.Cut(tkn[1:len(tkn)-1], ","); hi != "" && atoi(lo) > atoi(hi) {
			return tkn // the wrong way round, which is an error in both
		}

		return "*"
	case tkn[1] >= '1' && tkn[1] <= '9', len(tkn) > 2 && tkn[1] != 'x':
		return "a"
	default:
		return tkn
	}
}

// atoi reads the digits s; a number too large is the largest.
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// setUncompiledPattern keeps p as "pattern" among s's extensions.
func (s *Schema) setUncompiledPattern(p string) {
	quoted, _ := jsontext.AppendQuote(nil, p) // p was read from JSON, so it is valid UTF-8

	ext := `{"pattern":` + string(quoted)
	if rest := bytes.TrimSpace(s.Extensions); len(rest) > 0 {
		ext += "," + string(rest[1:])
	} else {
		ext += "}"
	}

	s.Extensions = Extensions(ext)
}

// uncompiledPattern returns the "pattern" among s's extensions, which [Schema.readPattern] leaves there where Go's
// regexp cannot compile it, and the extensions without it.
func (s *Schema) uncompiledPattern() (string, Extensions, bool) {
	val, rest, ok := takeExtension(s.Extensions, "pattern")
	if !ok || s.Pattern != nil || val.Kind() != jsontext.KindString {
		return "", s.Extensions, false
	}

	var p string
	if err := json.Unmarshal(val, &p); err != nil {
		return "", s.Extensions, false
	}

	return p, rest, true
}

// ecmaToRE2 rewrites ECMA-262's \uXXXX escapes as RE2's \x{XXXX}.
func ecmaToRE2(p string) string {
	return rewriteEscapes(p, func(rest string) (string, int) {
		if len(rest) >= 5 && rest[0] == 'u' && isHex(rest[1:5]) {
			return `\x{` + rest[1:5] + `}`, 5
		}

		return "", 0
	})
}

// re2ToECMA rewrites RE2's \x{X} to \x{XXXX} as ECMA-262's \uXXXX.
func re2ToECMA(p string) string {
	return rewriteEscapes(p, func(rest string) (string, int) {
		if len(rest) < 3 || rest[0] != 'x' || rest[1] != '{' {
			return "", 0
		}

		end := strings.IndexByte(rest, '}')
		if end < 3 || end > 6 || !isHex(rest[2:end]) {
			return "", 0
		}

		return `\u` + strings.Repeat("0", 6-end) + rest[2:end], end + 1
	})
}

// rewriteEscapes copies p, replacing an escape and the n bytes after its backslash where rewrite returns n > 0; an escaped backslash is never rewritten.
func rewriteEscapes(p string, rewrite func(rest string) (string, int)) string {
	var b strings.Builder

	for i := 0; i < len(p); i++ {
		if p[i] != '\\' || i+1 == len(p) {
			b.WriteByte(p[i])
			continue
		}

		if repl, n := rewrite(p[i+1:]); n > 0 {
			b.WriteString(repl)

			i += n

			continue
		}

		b.WriteString(p[i : i+2])
		i++
	}

	return b.String()
}

func isHex(s string) bool {
	for _, c := range s {
		if ('0' > c || c > '9') && ('a' > c || c > 'f') && ('A' > c || c > 'F') {
			return false
		}
	}

	return s != ""
}
