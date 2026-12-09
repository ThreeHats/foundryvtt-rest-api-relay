package main

import "strings"

// MDX escaping for the generated markdown. Docusaurus reads docs/md/api as MDX
// v3, where `{ }` is a JavaScript expression and `<name>` a JSX tag: either one
// in a doc comment or a ParamDef description fails the docs build with "Could
// not parse expression with acorn". Code spans, fenced blocks and existing
// backslash escapes are left alone, so escaping twice is safe.

func escapeMDX(s string) string {
	return escapeMDXText(s, false)
}

// escapeMDXCell also escapes the pipe and flattens line breaks: a table row is
// one line.
func escapeMDXCell(s string) string {
	return escapeMDXText(s, true)
}

// escapeMDXText is the shared scanner; cell also protects table syntax.
func escapeMDXText(s string, cell bool) string {
	var b strings.Builder
	b.Grow(len(s) + len(s)/8 + 8)

	lineStart := true
	for i := 0; i < len(s); {
		if lineStart && !cell {
			if end, ok := fencedBlockEnd(s, i); ok {
				b.WriteString(s[i:end])
				i = end
				lineStart = true
				continue
			}
		}

		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s):
			// Keeping an authored escape stops a second run doubling the backslash.
			if cell && (s[i+1] == '\n' || s[i+1] == '\r') {
				b.WriteByte(' ')
			} else {
				b.WriteByte('\\')
				b.WriteByte(s[i+1])
			}
			i += 2

		case c == '`':
			n := backtickRun(s, i)
			if end, ok := codeSpanEnd(s, i, n); ok {
				writeLiteral(&b, s[i:end], cell)
				i = end
			} else {
				b.WriteString(s[i : i+n])
				i += n
			}

		case c == '{' || c == '}':
			b.WriteByte('\\')
			b.WriteByte(c)
			i++

		case c == '<' && tagLike(s, i):
			b.WriteString("\\<")
			i++

		default:
			writeLiteral(&b, s[i:i+1], cell)
			i++
		}

		if i > 0 {
			lineStart = s[i-1] == '\n'
		}
	}

	return b.String()
}

// writeLiteral copies text verbatim, but still handles pipes and line breaks
// inside a table cell.
func writeLiteral(b *strings.Builder, text string, cell bool) {
	if !cell {
		b.WriteString(text)
		return
	}
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '|':
			b.WriteString("\\|")
		case '\n', '\r':
			b.WriteByte(' ')
		default:
			b.WriteByte(text[i])
		}
	}
}

func backtickRun(s string, i int) int {
	n := 0
	for i+n < len(s) && s[i+n] == '`' {
		n++
	}
	return n
}

// codeSpanEnd returns one byte past the closing run of n backticks. A code span
// closes on an equal-length run and cannot hold a blank line.
func codeSpanEnd(s string, i, n int) (int, bool) {
	for j := i + n; j < len(s); {
		if s[j] == '\n' && j+1 < len(s) && s[j+1] == '\n' {
			return 0, false // blank line ends the search
		}
		if s[j] != '`' {
			j++
			continue
		}
		run := backtickRun(s, j)
		if run == n {
			return j + run, true
		}
		j += run
	}
	return 0, false
}

// fencedBlockEnd reports a fenced block starting at i (a line start) and returns
// one byte past it.
func fencedBlockEnd(s string, i int) (int, bool) {
	marker, count, after, ok := fenceMarker(s, i)
	if !ok {
		return 0, false
	}

	j := lineEnd(s, after)
	for j < len(s) {
		j++ // step over the newline
		if m, c, a, ok := fenceMarker(s, j); ok && m == marker && c >= count {
			end := lineEnd(s, a)
			if end < len(s) {
				end++ // take the newline of the closing fence
			}
			return end, true
		}
		j = lineEnd(s, j)
	}
	return len(s), true
}

func fenceMarker(s string, i int) (byte, int, int, bool) {
	j := i
	for j < len(s) && j-i < 3 && s[j] == ' ' {
		j++
	}
	if j >= len(s) || (s[j] != '`' && s[j] != '~') {
		return 0, 0, 0, false
	}
	marker := s[j]
	count := 0
	for j+count < len(s) && s[j+count] == marker {
		count++
	}
	if count < 3 {
		return 0, 0, 0, false
	}
	return marker, count, j + count, true
}

func lineEnd(s string, i int) int {
	if k := strings.IndexByte(s[i:], '\n'); k >= 0 {
		return i + k
	}
	return len(s)
}

// tagLike reports whether the "<" at i can start a JSX tag. A "<" before a space
// or digit is safe, and MDX reads an autolink as a link rather than a tag.
func tagLike(s string, i int) bool {
	if i+1 >= len(s) {
		return false
	}
	c := s[i+1]
	if !isLetter(c) && c != '/' && c != '!' && c != '?' {
		return false
	}
	return !autolink(s, i)
}

func autolink(s string, i int) bool {
	hasMark := false
	for j := i + 1; j < len(s); j++ {
		c := s[j]
		switch {
		case c == '>':
			return hasMark && j > i+1
		case c == ':' || c == '@':
			hasMark = true
		case c == ' ' || c == '\t' || c == '\n' || c == '<':
			return false
		}
	}
	return false
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
