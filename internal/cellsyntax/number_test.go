package cellsyntax

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func FuzzParseNumberParity(f *testing.F) {
	legacyPattern := regexp.MustCompile(`^([+-]?[0-9][0-9,]*(?:\.[0-9]+)?)\s*(%|[kmgtpe]i?b?|b)?$`)
	legacyScales := map[string]float64{
		"": 1, "%": 1, "b": 1,
		"k": 1 << 10, "kb": 1 << 10, "kib": 1 << 10,
		"m": 1 << 20, "mb": 1 << 20, "mib": 1 << 20,
		"g": 1 << 30, "gb": 1 << 30, "gib": 1 << 30,
		"t": 1 << 40, "tb": 1 << 40, "tib": 1 << 40,
		"p": 1 << 50, "pb": 1 << 50, "pib": 1 << 50,
		"e": 1 << 60, "eb": 1 << 60, "eib": 1 << 60,
	}
	for unit := range legacyScales {
		f.Add("-1,234.50\t" + unit)
		f.Add("-1,234.50\t" + strings.ToUpper(unit))
	}
	f.Add("12 \u212a\u0130B")
	for _, value := range []string{"", "-", "+0", "-0", "1,,", "1.0,", "1e9", "2ki", "2.i", "3\vmb", "3\u00a0mb", "3\r\nmb", "1\xff", strings.Repeat("9", 400)} {
		f.Add(value)
	}
	f.Fuzz(func(t *testing.T, value string) {
		var want float64
		var valid bool
		if match := legacyPattern.FindStringSubmatch(strings.ToLower(value)); match != nil {
			number, err := strconv.ParseFloat(strings.ReplaceAll(match[1], ",", ""), 64)
			if scale, present := legacyScales[match[2]]; err == nil && present {
				want, valid = number*scale, true
			}
		}
		got, ok := ParseNumber(value)
		if ok != valid || math.Float64bits(got) != math.Float64bits(want) {
			t.Fatalf("ParseNumber(%q) = %v, %v; legacy = %v, %v", value, got, ok, want, valid)
		}
	})
}
