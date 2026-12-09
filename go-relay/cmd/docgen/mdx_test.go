package main

import "testing"

func TestEscapeMDX(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "brace in prose",
			in:   `Criteria object, e.g. {"crMin":5}`,
			want: `Criteria object, e.g. \{"crMin":5\}`,
		},
		{
			name: "brace in code span",
			in:   "Poll `GET /auth/key-request/{code}/status` until done",
			want: "Poll `GET /auth/key-request/{code}/status` until done",
		},
		{
			name: "brace in code span and in prose",
			in:   "Gate with `{ \"op\": \"eq\" }`, for example {x, y}",
			want: "Gate with `{ \"op\": \"eq\" }`, for example \\{x, y\\}",
		},
		{
			name: "fenced block stays as it is",
			in:   "Send this:\n\n```json\n{\n  \"type\": \"auth\"\n}\n```\n\nThen wait {here}",
			want: "Send this:\n\n```json\n{\n  \"type\": \"auth\"\n}\n```\n\nThen wait \\{here\\}",
		},
		{
			name: "tilde fence stays as it is",
			in:   "~~~\n{a: 1}\n~~~\ntail {b}",
			want: "~~~\n{a: 1}\n~~~\ntail \\{b\\}",
		},
		{
			name: "escape is not doubled",
			in:   `Already \{safe\} and new {raw}`,
			want: `Already \{safe\} and new \{raw\}`,
		},
		{
			name: "double backslash before brace",
			in:   `A path \\ and {x}`,
			want: `A path \\ and \{x\}`,
		},
		{
			name: "tag-like angle bracket",
			in:   "Wrap it in <span> tags",
			want: `Wrap it in \<span> tags`,
		},
		{
			name: "closing tag and comment start",
			in:   "Use </div> or <!-- note -->",
			want: `Use \</div> or \<!-- note -->`,
		},
		{
			name: "angle bracket before space or digit",
			in:   "Use < 5 seconds and a < b",
			want: "Use < 5 seconds and a < b",
		},
		{
			name: "autolink stays as it is",
			in:   "See <https://example.com> for more",
			want: "See <https://example.com> for more",
		},
		{
			name: "angle bracket in code span",
			in:   "Connect to `ws://<host>/ws/api`",
			want: "Connect to `ws://<host>/ws/api`",
		},
		{
			name: "double backtick code span",
			in:   "Write ``a ` {b}`` then {c}",
			want: "Write ``a ` {b}`` then \\{c\\}",
		},
		{
			name: "unclosed backtick is plain text",
			in:   "A stray ` tick with {x}",
			want: `A stray ` + "`" + ` tick with \{x\}`,
		},
		{
			name: "backtick run does not cross a blank line",
			in:   "Open `here\n\nand {x} later `",
			want: "Open `here\n\nand \\{x\\} later `",
		},
		{
			name: "empty input",
			in:   "",
			want: "",
		},
		{
			name: "multibyte text",
			in:   "Value — {x}",
			want: `Value — \{x\}`,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := escapeMDX(c.in)
			if got != c.want {
				t.Errorf("escapeMDX(%q)\n got: %q\nwant: %q", c.in, got, c.want)
			}
		})
	}
}

func TestEscapeMDXIsIdempotent(t *testing.T) {
	inputs := []string{
		`Criteria object, e.g. {"crMin":5}`,
		"Poll `GET /auth/key-request/{code}/status` now",
		"Send this:\n\n```json\n{\"a\": 1}\n```\n\nDone {x}",
		"Wrap it in <span> tags",
		"See <https://example.com> for more",
	}
	for _, in := range inputs {
		once := escapeMDX(in)
		twice := escapeMDX(once)
		if once != twice {
			t.Errorf("escapeMDX is not idempotent for %q\n once: %q\ntwice: %q", in, once, twice)
		}
	}
}

func TestEscapeMDXCell(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "brace in prose",
			in:   `Criteria object, e.g. {"crMin":5}; keys are checked`,
			want: `Criteria object, e.g. \{"crMin":5\}; keys are checked`,
		},
		{
			name: "brace in code span",
			in:   "Operations to execute: `[{ type, params }]`",
			want: "Operations to execute: `[{ type, params }]`",
		},
		{
			name: "pipe is escaped in prose and in a code span",
			in:   "Use a | between `a | b` values",
			want: `Use a \| between ` + "`a \\| b`" + ` values`,
		},
		{
			name: "line break becomes a space",
			in:   "First line\nsecond line",
			want: "First line second line",
		},
		{
			name: "escaped pipe is not doubled",
			in:   `Use a \| here`,
			want: `Use a \| here`,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := escapeMDXCell(c.in)
			if got != c.want {
				t.Errorf("escapeMDXCell(%q)\n got: %q\nwant: %q", c.in, got, c.want)
			}
		})
	}
}
