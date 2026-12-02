// Package sgr implements the shared subset of terminal styling used by tblx.
package sgr

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Supported terminal style sequences.
const (
	Reset     = "\033[0m"
	Grey      = "\033[90m"
	Bold      = "\033[1m"
	Red       = "\033[31m"
	Green     = "\033[32m"
	Yellow    = "\033[33m"
	Cyan      = "\033[36m"
	White     = "\033[97m"
	Underline = "\033[4m"
	LightGrey = "\033[37m"
	Magenta   = "\033[35m"
)

// Pattern matches numeric SGR sequences and captures their parameters.
const Pattern = `\x1b\[([0-9;]*)m`

// Color wraps value in a control sequence and a reset.
func Color(code, value string) string { return code + value + Reset }

// Emphasize makes value bold, underlined, and white.
func Emphasize(value string) string { return Bold + Underline + White + value + Reset }

// Decorate applies semantic tone and emphasis to display text.
func Decorate(value, tone string, bold, underline bool) string {
	if bold {
		value = Emphasize(value)
	}
	if underline {
		value = Color(Underline, value)
	}
	switch tone {
	case "muted":
		return Color(Grey, value)
	case "emphasis":
		return Emphasize(value)
	case "info":
		return Color(Cyan, value)
	case "success":
		return Color(Green, value)
	case "warning":
		return Color(Yellow, value)
	case "critical":
		return Color(Red, value)
	default:
		return value
	}
}

// MetricGraph renders a scaled grayscale bar padded to width.
func MetricGraph(value, maxValue float64, width int) string {
	if width <= 0 {
		return ""
	}
	if value <= 0 || maxValue <= 0 {
		return strings.Repeat(" ", width)
	}
	filled := min(width, max(1, int(math.Round(value*float64(width)/maxValue))))
	shade := 238
	if maxValue > 1 {
		shade = 238 + int(math.Round((value-1)*17.0/(maxValue-1)))
	}
	shade = min(shade, 255)
	return fmt.Sprintf("\033[38;5;%dm%s%s%s", shade, strings.Repeat("▄", filled), Reset, strings.Repeat(" ", width-filled))
}

// PercentGraph renders a colored percentage bar padded to width.
func PercentGraph(value float64, width int) string {
	if width <= 0 {
		return ""
	}
	if value <= 0 {
		return strings.Repeat(" ", width)
	}
	clamped := math.Min(value, 100)
	filled := min(width, max(1, int(math.Round(clamped*float64(width)/100.0))))
	red, green, blue := PercentGraphColor(clamped)
	return fmt.Sprintf("\033[38;2;%d;%d;%dm%s%s%s", red, green, blue, strings.Repeat("▄", filled), Reset, strings.Repeat(" ", width-filled))
}

// PercentGraphColor returns the RGB components used for a percentage bar.
func PercentGraphColor(value float64) (int, int, int) {
	if value <= 80 {
		shade := min(255, 90+int(math.Round(value/80.0*165.0)))
		return shade, shade, shade
	}
	if value <= 90 {
		return 255, 255, 255 - int(math.Round((value-80.0)/10.0*255.0))
	}
	green := max(0, 255-int(math.Round((value-90.0)/10.0*255.0)))
	return 255, green, 0
}

// ToHTML escapes text and translates supported SGR sequences matched by pattern to spans.
func ToHTML(pattern *regexp.Regexp, value string) string {
	var output strings.Builder
	openSpans, lastIndex := 0, 0
	for _, match := range pattern.FindAllStringSubmatchIndex(value, -1) {
		output.WriteString(html.EscapeString(value[lastIndex:match[0]]))
		parameters := value[match[2]:match[3]]
		if parameters == "" || parameters == "0" {
			for openSpans > 0 {
				output.WriteString("</span>")
				openSpans--
			}
		} else if class, css := style(parameters); class != "" || css != "" {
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

func style(parameters string) (string, string) {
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
	return "", extendedForeground(parameters)
}

func extendedForeground(parameters string) string {
	parts := strings.Split(parameters, ";")
	if len(parts) == 3 && parts[0] == "38" && parts[1] == "5" {
		if shade, err := strconv.Atoi(parts[2]); err == nil && shade >= 232 && shade <= 255 {
			level := 8 + (shade-232)*10
			return fmt.Sprintf("color:rgb(%d,%d,%d)", level, level, level)
		}
	}
	if len(parts) == 5 && parts[0] == "38" && parts[1] == "2" {
		return fmt.Sprintf("color:rgb(%s,%s,%s)", parts[2], parts[3], parts[4])
	}
	return ""
}
