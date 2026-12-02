package tblx

import (
	"regexp"

	"github.com/otuschhoff/tblx/internal/sgr"
)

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

var ANSIPattern = regexp.MustCompile(sgr.Pattern)

func Grey(value string) string        { return sgr.Color(ANSIGrey, value) }
func Yellow(value string) string      { return sgr.Color(ANSIYellow, value) }
func Cyan(value string) string        { return sgr.Color(ANSICyan, value) }
func Red(value string) string         { return sgr.Color(ANSIRed, value) }
func Green(value string) string       { return sgr.Color(ANSIGreen, value) }
func Magenta(value string) string     { return sgr.Color(ANSIMagenta, value) }
func Bold(value string) string        { return sgr.Emphasize(value) }
func LightHeader(value string) string { return sgr.Color(ANSILightGrey, value) }
func MetricGraphCell(value, maxValue float64, width int) string {
	return sgr.MetricGraph(value, maxValue, width)
}
func PercentGraphCell(value float64, width int) string { return sgr.PercentGraph(value, width) }
func PercentGraphColor(value float64) (int, int, int)  { return sgr.PercentGraphColor(value) }
func StripANSI(value string) string                    { return ANSIPattern.ReplaceAllString(value, "") }
func ANSIToHTML(value string) string                   { return sgr.ToHTML(ANSIPattern, value) }
