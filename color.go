package tblx

import (
	"regexp"

	"github.com/otuschhoff/tblx/internal/sgr"
)

// Terminal SGR control sequences used by the root formatting helpers.
const (
	ANSIReset     = sgr.Reset
	ANSIGrey      = sgr.Grey
	ANSIBold      = sgr.Bold
	ANSIRed       = sgr.Red
	ANSIGreen     = sgr.Green
	ANSIYellow    = sgr.Yellow
	ANSICyan      = sgr.Cyan
	ANSIWhite     = sgr.White
	ANSIUnderline = sgr.Underline
	ANSILightGrey = sgr.LightGrey
	ANSIMagenta   = sgr.Magenta
)

// ANSIPattern matches numeric SGR sequences and captures their parameters.
var ANSIPattern = regexp.MustCompile(sgr.Pattern)

// Grey wraps value in grey terminal styling and a reset.
func Grey(value string) string { return sgr.Color(ANSIGrey, value) }

// Yellow wraps value in yellow terminal styling and a reset.
func Yellow(value string) string { return sgr.Color(ANSIYellow, value) }

// Cyan wraps value in cyan terminal styling and a reset.
func Cyan(value string) string { return sgr.Color(ANSICyan, value) }

// Red wraps value in red terminal styling and a reset.
func Red(value string) string { return sgr.Color(ANSIRed, value) }

// Green wraps value in green terminal styling and a reset.
func Green(value string) string { return sgr.Color(ANSIGreen, value) }

// Magenta wraps value in magenta terminal styling and a reset.
func Magenta(value string) string { return sgr.Color(ANSIMagenta, value) }

// Bold applies the legacy emphasis style: bold, underlined, and white.
func Bold(value string) string { return sgr.Emphasize(value) }

// LightHeader applies light-grey terminal styling and a reset.
func LightHeader(value string) string { return sgr.Color(ANSILightGrey, value) }

// MetricGraphCell renders a grayscale bar scaled to maxValue and padded to width.
func MetricGraphCell(value, maxValue float64, width int) string {
	return sgr.MetricGraph(value, maxValue, width)
}

// PercentGraphCell renders a colored percentage bar padded to width.
func PercentGraphCell(value float64, width int) string { return sgr.PercentGraph(value, width) }

// PercentGraphColor returns the RGB components used for a percentage bar.
func PercentGraphColor(value float64) (int, int, int) { return sgr.PercentGraphColor(value) }

// StripANSI removes numeric SGR sequences, not arbitrary terminal control codes.
func StripANSI(value string) string { return sgr.Strip(ANSIPattern, value) }

// SanitizeANSI removes non-SGR escape sequences, C0/C1 control characters, and
// Unicode Bidi controls while preserving numeric SGR sequences and newlines.
func SanitizeANSI(value string) string { return sgr.Sanitize(value) }

// ANSIToHTML escapes text and translates supported SGR styles to spans.
func ANSIToHTML(value string) string { return sgr.ToHTML(ANSIPattern, value) }
