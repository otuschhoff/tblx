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

const (
	escapePrefix                = "\x1b["
	sgrEnd                      = "m"
	resetParameter              = "0"
	greyParameter               = "90"
	boldParameter               = "1"
	redParameter                = "31"
	greenParameter              = "32"
	yellowParameter             = "33"
	cyanParameter               = "36"
	whiteParameter              = "97"
	underlineParameter          = "4"
	lightGreyParameter          = "37"
	magentaParameter            = "35"
	extendedForegroundParameter = "38"
	indexedColorMode            = "5"
	trueColorMode               = "2"
	indexedColorPrefix          = escapePrefix + extendedForegroundParameter + ";" + indexedColorMode + ";"
	trueColorPrefix             = escapePrefix + extendedForegroundParameter + ";" + trueColorMode + ";"
)

// Supported terminal style sequences.
const (
	Reset     = escapePrefix + resetParameter + sgrEnd
	Grey      = escapePrefix + greyParameter + sgrEnd
	Bold      = escapePrefix + boldParameter + sgrEnd
	Red       = escapePrefix + redParameter + sgrEnd
	Green     = escapePrefix + greenParameter + sgrEnd
	Yellow    = escapePrefix + yellowParameter + sgrEnd
	Cyan      = escapePrefix + cyanParameter + sgrEnd
	White     = escapePrefix + whiteParameter + sgrEnd
	Underline = escapePrefix + underlineParameter + sgrEnd
	LightGrey = escapePrefix + lightGreyParameter + sgrEnd
	Magenta   = escapePrefix + magentaParameter + sgrEnd
)

const (
	graphGlyph          = "▄"
	fullPercent         = 100
	warningPercent      = 80
	criticalPercent     = 90
	minimumPercentShade = 90
	minimumMetricShade  = 238
	firstGrayIndex      = 232
	lastGrayIndex       = 255
	firstGrayLevel      = 8
	grayLevelStep       = 10
	maxColorChannel     = 255
)

// Pattern matches numeric SGR sequences and captures their parameters.
const Pattern = `\x1b\[([0-9;]*)m`

func noDefaultSGR(pattern *regexp.Regexp, value string) bool {
	return pattern.String() == Pattern && !strings.Contains(value, escapePrefix)
}

// Strip removes sequences matched by pattern, skipping the default matcher for plain text.
func Strip(pattern *regexp.Regexp, value string) string {
	if noDefaultSGR(pattern, value) {
		return value
	}
	return pattern.ReplaceAllString(value, "")
}

// Color wraps value in a control sequence and a reset.
func Color(code, value string) string { return code + value + Reset }

// Emphasize makes value bold, underlined, and white.
func Emphasize(value string) string { return Bold + Underline + White + value + Reset }

// MetricGraph renders a scaled grayscale bar padded to width.
func MetricGraph(value, maxValue float64, width int) string {
	if width <= 0 {
		return ""
	}
	if value <= 0 || maxValue <= 0 {
		return strings.Repeat(" ", width)
	}
	filled := min(width, max(1, int(math.Round(value*float64(width)/maxValue))))
	shade := minimumMetricShade
	if maxValue > 1 {
		shade += int(math.Round((value - 1) * (lastGrayIndex - minimumMetricShade) / (maxValue - 1)))
	}
	shade = min(shade, lastGrayIndex)
	return fmt.Sprintf(indexedColorPrefix+"%d"+sgrEnd+"%s%s%s", shade, strings.Repeat(graphGlyph, filled), Reset, strings.Repeat(" ", width-filled))
}

// PercentGraph renders a colored percentage bar padded to width.
func PercentGraph(value float64, width int) string {
	if width <= 0 {
		return ""
	}
	if value <= 0 {
		return strings.Repeat(" ", width)
	}
	clamped := math.Min(value, fullPercent)
	filled := min(width, max(1, int(math.Round(clamped*float64(width)/fullPercent))))
	red, green, blue := PercentGraphColor(clamped)
	return fmt.Sprintf(trueColorPrefix+"%d;%d;%d"+sgrEnd+"%s%s%s", red, green, blue, strings.Repeat(graphGlyph, filled), Reset, strings.Repeat(" ", width-filled))
}

// PercentGraphColor returns the RGB components used for a percentage bar.
func PercentGraphColor(value float64) (int, int, int) {
	if value <= warningPercent {
		shade := min(maxColorChannel, minimumPercentShade+int(math.Round(value/warningPercent*(maxColorChannel-minimumPercentShade))))
		return shade, shade, shade
	}
	if value <= criticalPercent {
		return maxColorChannel, maxColorChannel, maxColorChannel - int(math.Round((value-warningPercent)/(criticalPercent-warningPercent)*maxColorChannel))
	}
	green := max(0, maxColorChannel-int(math.Round((value-criticalPercent)/(fullPercent-criticalPercent)*maxColorChannel)))
	return maxColorChannel, green, 0
}

// ToHTML escapes text and translates supported SGR sequences matched by pattern to spans.
func ToHTML(pattern *regexp.Regexp, value string) string {
	if noDefaultSGR(pattern, value) {
		return html.EscapeString(value)
	}
	var output strings.Builder
	openSpans, lastIndex := 0, 0
	for _, match := range pattern.FindAllStringSubmatchIndex(value, -1) {
		output.WriteString(html.EscapeString(value[lastIndex:match[0]]))
		parameters := value[match[2]:match[3]]
		if parameters == "" || parameters == resetParameter {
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
	case boldParameter:
		return "ansi-bold", ""
	case underlineParameter:
		return "ansi-underline", ""
	case redParameter:
		return "ansi-red", ""
	case greenParameter:
		return "ansi-green", ""
	case yellowParameter:
		return "ansi-yellow", ""
	case cyanParameter:
		return "ansi-cyan", ""
	case lightGreyParameter, whiteParameter:
		return "ansi-white", ""
	case greyParameter:
		return "ansi-grey", ""
	}
	return "", extendedForeground(parameters)
}

func extendedForeground(parameters string) string {
	parts := strings.Split(parameters, ";")
	if len(parts) == 3 && parts[0] == extendedForegroundParameter && parts[1] == indexedColorMode {
		if shade, err := strconv.Atoi(parts[2]); err == nil && shade >= firstGrayIndex && shade <= lastGrayIndex {
			level := firstGrayLevel + (shade-firstGrayIndex)*grayLevelStep
			return fmt.Sprintf("color:rgb(%d,%d,%d)", level, level, level)
		}
	}
	if len(parts) == 5 && parts[0] == extendedForegroundParameter && parts[1] == trueColorMode {
		return fmt.Sprintf("color:rgb(%s,%s,%s)", parts[2], parts[3], parts[4])
	}
	return ""
}
