// Package sgr implements the shared subset of terminal styling used by tblx.
package sgr

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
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

// IsDefaultPattern reports whether pattern is non-nil and matches the standard SGR pattern.
func IsDefaultPattern(pattern *regexp.Regexp) bool {
	return pattern != nil && pattern.String() == Pattern
}

func noDefaultSGR(pattern *regexp.Regexp, value string) bool {
	return IsDefaultPattern(pattern) && !strings.Contains(value, escapePrefix)
}

// Strip removes sequences matched by pattern, skipping the default matcher for plain text.
// A nil pattern leaves value unchanged.
func Strip(pattern *regexp.Regexp, value string) string {
	if pattern == nil || noDefaultSGR(pattern, value) {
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
// A nil pattern escapes value without translating SGR sequences.
func ToHTML(pattern *regexp.Regexp, value string) string {
	if pattern == nil || noDefaultSGR(pattern, value) {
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
		red, okRed := parseColorChannel(parts[2])
		green, okGreen := parseColorChannel(parts[3])
		blue, okBlue := parseColorChannel(parts[4])
		if okRed && okGreen && okBlue {
			return fmt.Sprintf("color:rgb(%d,%d,%d)", red, green, blue)
		}
	}
	return ""
}

func parseColorChannel(value string) (int, bool) {
	channel, err := strconv.Atoi(value)
	return channel, err == nil && channel >= 0 && channel <= maxColorChannel
}

// Sanitize removes non-SGR escape sequences, C0/C1 control characters, and
// Unicode Bidi controls while preserving numeric SGR sequences and newlines.
// Tabs, carriage returns, and Unicode line/paragraph separators become spaces.
func Sanitize(value string) string {
	if !needsSanitize(value) {
		return value
	}
	var out strings.Builder
	out.Grow(len(value))
	for index := 0; index < len(value); {
		if value[index] == '\x1b' {
			next, keep := consumeEscape(value, index)
			if keep {
				out.WriteString(value[index:next])
			}
			index = next
			continue
		}
		char, size := utf8.DecodeRuneInString(value[index:])
		index += size
		switch char {
		case '\n':
			out.WriteByte('\n')
		case '\t', '\r', '\u0085', '\u2028', '\u2029':
			out.WriteByte(' ')
		default:
			if unicode.IsControl(char) || unicode.Is(unicode.Bidi_Control, char) {
				continue
			}
			out.WriteRune(char)
		}
	}
	return out.String()
}

func needsSanitize(value string) bool {
	for index := range len(value) {
		ch := value[index]
		if ch == '\n' {
			continue
		}
		if ch < ' ' || ch >= 0x7f {
			return true
		}
	}
	return false
}

const (
	oscPrefix    = "\x1b]"
	stTerminator = "\x1b\\"
)

func consumeEscape(value string, start int) (next int, keepSGR bool) {
	if start+1 >= len(value) {
		return start + 1, false
	}
	switch value[start+1] {
	case '[':
		return consumeCSI(value, start)
	case ']':
		return consumeOSC(value, start+len(oscPrefix)), false
	default:
		_, size := utf8.DecodeRuneInString(value[start+1:])
		return start + 1 + size, false
	}
}

func consumeCSI(value string, start int) (next int, keepSGR bool) {
	numericOnly := true
	index := start + len(escapePrefix)
	for index < len(value) {
		ch := value[index]
		if ch >= 0x40 && ch <= 0x7e {
			return index + 1, ch == 'm' && numericOnly
		}
		if ch < 0x20 || ch > 0x3f {
			return index, false
		}
		if (ch < '0' || ch > '9') && ch != ';' {
			numericOnly = false
		}
		index++
	}
	return index, false
}

func consumeOSC(value string, index int) int {
	for index < len(value) {
		if value[index] == '\a' {
			return index + 1
		}
		if strings.HasPrefix(value[index:], stTerminator) {
			return index + len(stTerminator)
		}
		index++
	}
	return index
}
