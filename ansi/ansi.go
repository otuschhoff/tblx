package ansi

import (
	"regexp"

	"github.com/otuschhoff/tblx/internal/sgr"
)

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

var Pattern = regexp.MustCompile(sgr.Pattern)

func Color(code, value string) string { return sgr.Color(code, value) }
func Strip(value string) string       { return Pattern.ReplaceAllString(value, "") }
func MetricGraph(value, maxValue float64, width int) string {
	return sgr.MetricGraph(value, maxValue, width)
}
func PercentGraph(value float64, width int) string    { return sgr.PercentGraph(value, width) }
func PercentGraphColor(value float64) (int, int, int) { return sgr.PercentGraphColor(value) }
func ToHTML(value string) string                      { return sgr.ToHTML(Pattern, value) }
