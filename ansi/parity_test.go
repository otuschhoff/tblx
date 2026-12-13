package ansi_test

import (
	"math"
	"regexp"
	"testing"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/ansi"
)

func TestANSIParity(t *testing.T) {
	for _, value := range []string{"", "plain <tag>&", "\x1b[1m\x1b[31mred\x1b[m", "\x1b[38;5;217mx", "\x1b[38;2;1;2;3mx", "\x1b[1;31mcombined\x1b[2J", "\x1b[38;5;999mignored"} {
		if ansi.Strip(value) != tblx.StripANSI(value) || ansi.ToHTML(value) != tblx.ANSIToHTML(value) {
			t.Errorf("strip or HTML conversion differs for %q", value)
		}
	}
	if got := ansi.Strip("\x1b[31mx\x1b[2J"); got != "x\x1b[2J" {
		t.Errorf("unexpected non-SGR stripping: %q", got)
	}
	for _, value := range []float64{math.Inf(-1), -5, 0, 25, 80, 100, 150, math.Inf(1), math.NaN()} {
		for _, width := range []int{-1, 0, 1, 5} {
			if ansi.MetricGraph(value, 100, width) != tblx.MetricGraphCell(value, 100, width) ||
				ansi.PercentGraph(value, width) != tblx.PercentGraphCell(value, width) {
				t.Errorf("graph differs for value %v and width %d", value, width)
			}
		}
	}
	for _, maximum := range []float64{-1, 0, 100, math.Inf(1)} {
		if ansi.MetricGraph(25, maximum, 4) != tblx.MetricGraphCell(25, maximum, 4) {
			t.Errorf("metric graph differs for maximum %v", maximum)
		}
	}
}

func TestGraphBounds(t *testing.T) {
	for _, test := range []struct {
		name string
		got  string
		want string
	}{
		{name: "zero width", got: ansi.MetricGraph(100, 100, 0)},
		{name: "invalid maximum", got: ansi.MetricGraph(5, 0, 3), want: "   "},
		{name: "minimum fill", got: ansi.MetricGraph(1, 100, 3), want: "\x1b[38;5;238m\u2584\x1b[0m  "},
		{name: "maximum fill and shade", got: ansi.MetricGraph(150, 100, 3), want: "\x1b[38;5;255m\u2584\u2584\u2584\x1b[0m"},
		{name: "percent cap", got: ansi.PercentGraph(150, 2), want: "\x1b[38;2;255;0;0m\u2584\u2584\x1b[0m"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Errorf("graph = %q, want %q", test.got, test.want)
			}
		})
	}
}

func TestANSIPatternsRemainIndependent(t *testing.T) {
	root, adapter := tblx.ANSIPattern, ansi.Pattern
	t.Cleanup(func() { tblx.ANSIPattern, ansi.Pattern = root, adapter })
	tblx.ANSIPattern = regexp.MustCompile(`<(1)>`)
	ansi.Pattern = regexp.MustCompile(`\[(1)\]`)
	const input = "<1>[1]x"
	if got := tblx.StripANSI(input); got != "[1]x" {
		t.Errorf("root strip = %q", got)
	}
	if got := ansi.Strip(input); got != "<1>x" {
		t.Errorf("adapter strip = %q", got)
	}
	if got := tblx.ANSIToHTML(input); got != `<span class="ansi-bold">[1]x</span>` {
		t.Errorf("root HTML = %q", got)
	}
	if got := ansi.ToHTML(input); got != `&lt;1&gt;<span class="ansi-bold">x</span>` {
		t.Errorf("adapter HTML = %q", got)
	}
}

func TestNilPatternAndTrueColorValidation(t *testing.T) {
	root, adapter := tblx.ANSIPattern, ansi.Pattern
	t.Cleanup(func() { tblx.ANSIPattern, ansi.Pattern = root, adapter })
	tblx.ANSIPattern, ansi.Pattern = nil, nil
	const styled = "\x1b[31m<tag>\x1b[0m"
	if got := tblx.StripANSI(styled); got != styled {
		t.Errorf("nil root StripANSI = %q, want %q", got, styled)
	}
	if got := ansi.Strip(styled); got != styled {
		t.Errorf("nil adapter Strip = %q, want %q", got, styled)
	}
	const escaped = "\x1b[31m&lt;tag&gt;\x1b[0m"
	if got := tblx.ANSIToHTML(styled); got != escaped {
		t.Errorf("nil root ANSIToHTML = %q, want %q", got, escaped)
	}
	if got := ansi.ToHTML(styled); got != escaped {
		t.Errorf("nil adapter ToHTML = %q, want %q", got, escaped)
	}

	tblx.ANSIPattern, ansi.Pattern = root, adapter
	for _, invalid := range []string{"\x1b[38;2;;;mx", "\x1b[38;2;256;0;0mx", "\x1b[38;2;0;999;0mx"} {
		if got := ansi.ToHTML(invalid); got != "x" {
			t.Errorf("ToHTML(%q) = %q, want plain %q", invalid, got, "x")
		}
	}
	if got, want := ansi.ToHTML("\x1b[38;2;12;34;56mx"), `<span style="color:rgb(12,34,56)">x</span>`; got != want {
		t.Errorf("valid true-color HTML = %q, want %q", got, want)
	}
}

func TestSanitizePreservesSGRAndStripsTerminalControls(t *testing.T) {
	input := "\x1b[32mok\x1b[0m\n\tline\x1b[2J\x1b]52;c;YWJj\a\x1b]8;;https://example.test\x1b\\link\x1b]8;;\x1b\\\u202e\r\x00"
	want := "\x1b[32mok\x1b[0m\n linelink "
	if got := ansi.Sanitize(input); got != want {
		t.Fatalf("ansi.Sanitize = %q, want %q", got, want)
	}
	if got := tblx.SanitizeANSI(input); got != want {
		t.Fatalf("tblx.SanitizeANSI = %q, want %q", got, want)
	}
	const plain = "normal\nmultiline text"
	if got := ansi.Sanitize(plain); got != plain {
		t.Errorf("ansi.Sanitize modified clean text: %q", got)
	}
}
