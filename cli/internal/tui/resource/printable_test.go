package resource

import "testing"

func TestLineHoldsNothingATerminalActsOn(t *testing.T) {
	cases := map[string]string{
		"plain, with é and 👍":            "plain, with é and 👍",
		"two\nlines":                     "two lines",
		"\x1b[31mred\x1b[0m":             "red",
		"\x1b]0;a title\x07after":        "after",
		"\x1b]8;;https://evil\x1b\\link": "link",
		"tab\there":                      "tab here",
		"bob\u202egnp.exe":               "bob gnp.exe",
		"bell\x07 rings":                 "bell  rings",
	}

	for in, want := range cases {
		got := Line(in)
		for _, r := range got {
			if unprintable(r) {
				t.Errorf("Line(%q) = %q, which still holds %q", in, got, r)
			}
		}
		if got != want {
			t.Errorf("Line(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLinesKeepsLineBreaks(t *testing.T) {
	if got := Lines("one\r\n\x1b[2Jtwo\n"); got != "one\ntwo\n" {
		t.Errorf("Lines = %q", got)
	}
}

func TestAPrintableRowKeepsItsRefAndTheOriginal(t *testing.T) {
	row := Row{Cells: []string{"a\nb"}, Ref: []string{"a\nb"}, Detail: []Field{{Label: "Reason", Value: "x\ny"}}}
	got := row.Printable()

	if got.Cells[0] != "a b" || got.Detail[0].Value != "x y" {
		t.Errorf("printable row = %+v", got)
	}
	if got.Ref[0] != "a\nb" || row.Cells[0] != "a\nb" {
		t.Error("Printable changed the reference or the row it was given")
	}
}
