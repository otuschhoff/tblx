package tabular

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	ANSIReset     = "\033[0m"
	ANSIGrey      = "\033[90m"
	ANSIBold      = "\033[1m"
	ANSIRed       = "\033[31m"
	ANSIGreen     = "\033[32m"
	ANSIYellow    = "\033[33m"
	ANSICyan      = "\033[36m"
	ANSIWhite     = "\033[97m"
	ANSIUnderline = "\033[4m"
	ANSILightGrey = "\033[37m"
	ANSIMagenta   = "\033[35m"
)

var ANSIPattern = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

func color(code, value string) string { return code + value + ANSIReset }
func Grey(value string) string        { return color(ANSIGrey, value) }
func Yellow(value string) string      { return color(ANSIYellow, value) }
func Cyan(value string) string        { return color(ANSICyan, value) }
func Red(value string) string         { return color(ANSIRed, value) }
func Green(value string) string       { return color(ANSIGreen, value) }
func Magenta(value string) string     { return color(ANSIMagenta, value) }
func Bold(value string) string        { return ANSIBold + ANSIUnderline + ANSIWhite + value + ANSIReset }
func LightHeader(value string) string { return color(ANSILightGrey, value) }
func MetricGraphCell(value, maxValue float64, width int) string {
	if width <= 0 {
		return ""
	}
	if value <= 0 || maxValue <= 0 {
		return strings.Repeat(" ", width)
	}
	filled := int(math.Round(value * float64(width) / maxValue))
	if filled < 1 {
		filled = 1
	}
	if filled > width {
		filled = width
	}
	shade := 238
	if maxValue > 1 {
		shade = 238 + int(math.Round((value-1)*17.0/(maxValue-1)))
	}
	if shade > 255 {
		shade = 255
	}
	return fmt.Sprintf("\033[38;5;%dm%s%s%s", shade, strings.Repeat("▄", filled), ANSIReset, strings.Repeat(" ", width-filled))
}
func PercentGraphCell(value float64, width int) string {
	if width <= 0 {
		return ""
	}
	if value <= 0 {
		return strings.Repeat(" ", width)
	}
	clamped := math.Min(value, 100)
	filled := int(math.Round(clamped * float64(width) / 100.0))
	if filled < 1 {
		filled = 1
	}
	if filled > width {
		filled = width
	}
	red, green, blue := PercentGraphColor(clamped)
	return fmt.Sprintf("\033[38;2;%d;%d;%dm%s%s%s", red, green, blue, strings.Repeat("▄", filled), ANSIReset, strings.Repeat(" ", width-filled))
}
func PercentGraphColor(value float64) (int, int, int) {
	if value <= 80 {
		shade := 90 + int(math.Round(value/80.0*165.0))
		if shade > 255 {
			shade = 255
		}
		return shade, shade, shade
	}
	if value <= 90 {
		return 255, 255, 255 - int(math.Round((value-80.0)/10.0*255.0))
	}
	green := 255 - int(math.Round((value-90.0)/10.0*255.0))
	if green < 0 {
		green = 0
	}
	return 255, green, 0
}
func StripANSI(value string) string { return ANSIPattern.ReplaceAllString(value, "") }
func ANSIToHTML(value string) string {
	var output strings.Builder
	openSpans, lastIndex := 0, 0
	for _, match := range ANSIPattern.FindAllStringSubmatchIndex(value, -1) {
		output.WriteString(html.EscapeString(value[lastIndex:match[0]]))
		parameters := value[match[2]:match[3]]
		if parameters == "" || parameters == "0" {
			for openSpans > 0 {
				output.WriteString("</span>")
				openSpans--
			}
		} else if class, css := ansiStyle(parameters); class != "" || css != "" {
			output.WriteString("<span")
			if class != "" {
				output.WriteString(" class=\"")
				output.WriteString(class)
				output.WriteString("\"")
			}
			if css != "" {
				output.WriteString(" style=\"")
				output.WriteString(css)
				output.WriteString("\"")
			}
			output.WriteString(">")
			openSpans++
		}
		lastIndex = match[1]
	}
	output.WriteString(html.EscapeString(value[lastIndex:]))
	for openSpans > 0 {
		output.WriteString("</span>")
		openSpans--
	}
	return output.String()
}
func ansiStyle(parameters string) (string, string) {
	switch parameters {
	case "1":
		return "ansi-bold", ""
	case "4":
		return "ansi-underline", ""
	case "31":
		return "ansi-red", ""
	case "32":
		return "ansi-green", ""
	case "33":
		return "ansi-yellow", ""
	case "36":
		return "ansi-cyan", ""
	case "37", "97":
		return "ansi-white", ""
	case "90":
		return "ansi-grey", ""
	}
	parts := strings.Split(parameters, ";")
	if len(parts) == 3 && parts[0] == "38" && parts[1] == "5" {
		if shade, err := strconv.Atoi(parts[2]); err == nil && shade >= 232 && shade <= 255 {
			level := 8 + (shade-232)*10
			return "", fmt.Sprintf("color:rgb(%d,%d,%d)", level, level, level)
		}
	}
	if len(parts) == 5 && parts[0] == "38" && parts[1] == "2" {
		return "", fmt.Sprintf("color:rgb(%s,%s,%s)", parts[2], parts[3], parts[4])
	}
	return "", ""
}
