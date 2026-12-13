// Package ansi provides terminal styling and conversions for SGR sequences.
package ansi

import (
	"regexp"

	"github.com/otuschhoff/tblx/internal/sgr"
)

// SGR control sequences used by the terminal renderer.
const (
	Reset     = sgr.Reset
	Grey      = sgr.Grey
	Bold      = sgr.Bold
	Red       = sgr.Red
	Green     = sgr.Green
	Yellow    = sgr.Yellow
	Cyan      = sgr.Cyan
	White     = sgr.White
	Underline = sgr.Underline
	LightGrey = sgr.LightGrey
	Magenta   = sgr.Magenta
)

// Pattern matches numeric SGR sequences and captures their parameters, not other terminal controls.
var Pattern = regexp.MustCompile(sgr.Pattern)

// Color prefixes value with code and appends Reset.
func Color(code, value string) string { return sgr.Color(code, value) }

// Strip removes SGR sequences matched by Pattern.
func Strip(value string) string { return sgr.Strip(Pattern, value) }

// Sanitize removes non-SGR escape sequences, C0/C1 control characters, and
// Unicode Bidi controls while preserving numeric SGR sequences and newlines.
func Sanitize(value string) string { return sgr.Sanitize(value) }

// MetricGraph renders a grayscale bar scaled to maxValue, padded to width.
func MetricGraph(value, maxValue float64, width int) string {
	return sgr.MetricGraph(value, maxValue, width)
}

// PercentGraph renders a colored percentage bar padded to width.
func PercentGraph(value float64, width int) string { return sgr.PercentGraph(value, width) }

// PercentGraphColor returns the RGB components used for a percentage bar.
func PercentGraphColor(value float64) (int, int, int) { return sgr.PercentGraphColor(value) }

// ToHTML escapes text and translates supported SGR styles to spans.
// Unsupported SGR sequences are discarded; this is not a terminal emulator.
func ToHTML(value string) string { return sgr.ToHTML(Pattern, value) }
