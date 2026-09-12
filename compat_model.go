package tabular

import "github.com/jedib0t/go-pretty/v6/text"

func ToneColors(tone Tone) text.Colors {
	switch tone {
	case ToneMuted:
		return text.Colors{text.FgHiBlack}
	case ToneEmphasis:
		return text.Colors{text.Bold, text.Underline, text.FgHiWhite}
	case ToneInfo:
		return text.Colors{text.FgCyan}
	case ToneSuccess:
		return text.Colors{text.FgGreen}
	case ToneWarning:
		return text.Colors{text.FgYellow}
	case ToneCritical:
		return text.Colors{text.FgRed}
	default:
		return nil
	}
}
func ToneFromColors(colors text.Colors) Tone {
	for _, color := range colors {
		switch color {
		case text.FgHiBlack:
			return ToneMuted
		case text.FgGreen:
			return ToneSuccess
		case text.FgRed:
			return ToneCritical
		case text.FgYellow:
			return ToneWarning
		case text.FgCyan:
			return ToneInfo
		case text.Bold, text.Underline, text.FgHiWhite:
			return ToneEmphasis
		}
	}
	return ToneDefault
}
