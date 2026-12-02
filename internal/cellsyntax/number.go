// Package cellsyntax defines the display syntax used for numeric table cells.
package cellsyntax

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const binaryUnitBits = 10

const (
	kibi = 1 << (binaryUnitBits * (iota + 1))
	mebi
	gibi
	tebi
	pebi
	exbi
)

var byteUnits = map[string]float64{
	"b": 1,
	"k": kibi, "kb": kibi, "kib": kibi,
	"m": mebi, "mb": mebi, "mib": mebi,
	"g": gibi, "gb": gibi, "gib": gibi,
	"t": tebi, "tb": tebi, "tib": tebi,
	"p": pebi, "pb": pebi, "pib": pebi,
	"e": exbi, "eb": exbi, "eib": exbi,
}

// IsMissing reports whether normalized display text denotes a missing cell.
func IsMissing(value string) bool { return value == "" || value == "-" }

// IsBuiltinInteger reports whether default formatting yields decimal digits.
func IsBuiltinInteger(value any) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	default:
		return false
	}
}

// HasByteUnitEnding checks a display value for one of the known byte
// suffixes, without requiring the preceding text to be a number.
func HasByteUnitEnding(value string) bool {
	last, _ := utf8.DecodeLastRuneInString(value)
	return byteUnits[string(unicode.ToLower(last))] != 0
}

// ParseNumber parses already trimmed display text with case-insensitive units.
func ParseNumber(value string) (float64, bool) {
	end := numberEnd(value)
	if end == 0 {
		return 0, false
	}
	unit := strings.TrimLeft(value[end:], " \t\n\f\r")
	scale := 1.0
	if unit != "" && unit != "%" {
		scale = byteUnitScale(unit)
		if scale == 0 {
			return 0, false
		}
	}
	number, err := strconv.ParseFloat(strings.ReplaceAll(value[:end], ",", ""), 64)
	if err != nil {
		return 0, false
	}
	return number * scale, true
}

func byteUnitScale(unit string) float64 {
	if scale := byteUnits[unit]; scale != 0 {
		return scale
	}
	var lower [len("kib")]byte
	for index := 0; index < len(unit); index++ {
		character := unit[index]
		if character >= utf8.RuneSelf {
			return byteUnits[strings.ToLower(unit)]
		}
		if index == len(lower) {
			return 0
		}
		if character >= 'A' && character <= 'Z' {
			character += 'a' - 'A'
		}
		lower[index] = character
	}
	return byteUnits[string(lower[:len(unit)])]
}

func numberEnd(value string) int {
	end := 0
	if len(value) > 0 && (value[0] == '+' || value[0] == '-') {
		end++
	}
	if end >= len(value) || !isDigit(value[end]) {
		return 0
	}
	for end < len(value) && (isDigit(value[end]) || value[end] == ',') {
		end++
	}
	if end < len(value) && value[end] == '.' {
		end++
		firstDecimal := end
		for end < len(value) && isDigit(value[end]) {
			end++
		}
		if end == firstDecimal {
			return 0
		}
	}
	return end
}

func isDigit(character byte) bool { return character >= '0' && character <= '9' }
