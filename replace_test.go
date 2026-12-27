package misspell

import (
	"strings"
	"testing"
)

func TestReplaceIgnore(t *testing.T) {
	cases := []struct {
		ignore string
		text   string
	}{
		{"knwo,gae", "https://github.com/Unknwon, github.com/hnakamur/gaesessions"},
	}
	for line, tt := range cases {
		r := New()
		r.RemoveRule(strings.Split(tt.ignore, ","))
		r.Compile()

		got, _ := r.Replace(tt.text)
		if got != tt.text {
			t.Errorf("%d: Replace files want %q got %q", line, tt.text, got)
		}
	}
}

func TestReplaceLocale(t *testing.T) {
	cases := []struct {
		orig string
		want string
	}{
		{orig: "The colours are pretty", want: "The colors are pretty"},
		{orig: "summaries", want: "summaries"},
	}

	r := New()
	r.AddRuleList(DictAmerican)
	r.Compile()

	for _, test := range cases {
		t.Run(test.orig, func(t *testing.T) {
			t.Parallel()

			got, _ := r.Replace(test.orig)
			if got != test.want {
				t.Errorf("ReplaceLocale want %q got %q", test.orig, got)
			}
		})
	}
}

func TestReplace(t *testing.T) {
	cases := []struct {
		orig string
		want string
	}{
		{orig: "I live in Amercia", want: "I live in America"},
		{orig: "grill brocoli now", want: "grill broccoli now"},
		{orig: "There is a zeebra", want: "There is a zebra"},
		{orig: "foo other bar", want: "foo other bar"},
		{orig: "ten fiels", want: "ten fields"},
		{orig: "Closeing Time", want: "Closing Time"},
		{orig: "closeing Time", want: "closing Time"},
		{orig: " TOOD: foobar", want: " TODO: foobar"},
		{orig: " preceed ", want: " precede "},
		{orig: "preceeding", want: "preceding"},
		{orig: "functionallity", want: "functionality"},
	}

	r := New()

	for _, test := range cases {
		t.Run(test.orig, func(t *testing.T) {
			t.Parallel()

			got, _ := r.Replace(test.orig)
			if got != test.want {
				t.Errorf("Replace files want %q got %q", test.orig, got)
			}
		})
	}
}

func TestCheckReplace(t *testing.T) {
	t.Run("Nothing at all", func(t *testing.T) {
		t.Parallel()

		r := Replacer{
			engine:    NewStringReplacer("foo", "foobar"),
			corrected: map[string]string{"foo": "foobar"},
		}

		s := "nothing at all"

		news, diffs := r.Replace(s)
		if s != news || len(diffs) != 0 {
			t.Errorf("Basic recheck failed: %q vs %q", s, news)
		}
	})

	t.Run("Single, correct,.Correctedacements", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			orig     string
			expected string
		}{
			{
				orig:     "foo",
				expected: "foobar",
			},
			{
				orig:     "foo junk",
				expected: "foobar junk",
			},
			{
				orig:     "junk foo",
				expected: "junk foobar",
			},
			{
				orig:     "junk foo junk",
				expected: "junk foobar junk",
			},
		}

		for _, test := range testCases {
			orig := test.orig
			expected := test.expected

			t.Run(orig, func(t *testing.T) {
				t.Parallel()

				r := Replacer{
					engine:    NewStringReplacer("foo", "foobar", "runing", "running"),
					corrected: map[string]string{"foo": "foobar", "runing": "running"},
				}

				news, diffs := r.Replace(orig)
				if news != expected || len(diffs) != 1 || diffs[0].Original != "foo" && diffs[0].Corrected != expected && diffs[0].Column != 0 {
					t.Errorf("basic recheck failed %q vs %q", expected, news)
				}
			})
		}
	})

	t.Run("Incorrect.Correctedacements", func(t *testing.T) {
		t.Parallel()

		r := Replacer{
			engine:    NewStringReplacer("foo", "foobar"),
			corrected: map[string]string{"foo": "foobar"},
		}

		s := "food pruning"

		news, _ := r.Replace(s)
		if news != s {
			t.Errorf("incorrect.Correctedacement failed: %q vs %q", s, news)
		}
	})
}

func TestReplaceGoComments(t *testing.T) {
	t.Parallel()

	var r Replacer
	r.AddRuleList([]string{"colour", "color"})
	r.Compile()

	type position struct{ line, column int }

	tests := []struct {
		name      string
		input     string
		want      string
		positions []position
	}{
		{
			name:      "identifier and literal before line comment",
			input:     "var colour = \"colour\" // colour\n",
			want:      "var colour = \"colour\" // color\n",
			positions: []position{{1, 25}},
		},
		{
			name:      "code between block comments",
			input:     "/* colour */ var colour = \"colour\" /* colour */\n",
			want:      "/* color */ var colour = \"colour\" /* color */\n",
			positions: []position{{1, 3}, {1, 38}},
		},
		{
			name:      "multiline comment after Unicode code",
			input:     "package p\nconst 标识 = \"colour\" /* colour\nunchanged\ncolour */; const colour = 1\n",
			want:      "package p\nconst 标识 = \"colour\" /* color\nunchanged\ncolor */; const colour = 1\n",
			positions: []position{{2, 27}, {4, 0}},
		},
		{
			name:      "raw string and CRLF",
			input:     "var label = `// colour` // colour\r\n",
			want:      "var label = `// colour` // color\r\n",
			positions: []position{{1, 27}},
		},
		{
			name:      "filtered word in comment",
			input:     "/* unchanged */ var colour = 1 // colourful",
			want:      "/* unchanged */ var colour = 1 // colourful",
			positions: nil,
		},
		{
			name:      "email at end of line comment",
			input:     "// colour@example.org\n",
			want:      "// colour@example.org\n",
			positions: nil,
		},
		{
			name:      "path at end of line comment",
			input:     "// Open /tmp/colour\n",
			want:      "// Open /tmp/colour\n",
			positions: nil,
		},
		{
			name:      "block comment adjacent to code",
			input:     "var x=0/*colour is blue*/\n",
			want:      "var x=0/*color is blue*/\n",
			positions: []position{{1, 9}},
		},
		{
			name:      "no comment",
			input:     "var colour = \"colour\"",
			want:      "var colour = \"colour\"",
			positions: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, changes := r.ReplaceGo(tt.input)
			if got != tt.want {
				t.Errorf("ReplaceGo() = %q, want %q", got, tt.want)
			}

			if len(changes) != len(tt.positions) {
				t.Fatalf("got %d changes, want %d", len(changes), len(tt.positions))
			}

			lines := strings.SplitAfter(tt.input, "\n")
			for i, pos := range tt.positions {
				want := Diff{
					Filename: "", FullLine: lines[pos.line-1],
					Line: pos.line, Column: pos.column,
					Original: "colour", Corrected: "color",
				}
				if changes[i] != want {
					t.Errorf("change %d = %+v, want %+v", i, changes[i], want)
				}
			}
		})
	}
}
