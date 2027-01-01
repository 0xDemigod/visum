package core

import "strings"

var wideKatakana = []rune("ヲァィゥェォャュョッーアイウエオカキクケコサシスセソタチツテトナニヌネノハヒフヘホマミムメモヤユヨラリルレロワン")

func katakanaRune(r rune) rune {
	switch {
	case r >= '\uff66' && r <= '\uff9d':
		return wideKatakana[r-'\uff66']
	case r == '\uff9e':
		return '\u3099'
	case r == '\uff9f':
		return '\u309a'
	default:
		return r
	}
}

func isVoicedKatakana(r rune) bool {
	return r >= 'ガ' && r <= 'ヾ' && strings.ContainsRune("ガギグゲゴザジズゼゾダヂヅデドバパビピブプベペボポヴヷヸヹヺヾ", r)
}

func composedKatakana(base, mark rune) (rune, bool) {
	switch katakanaRune(mark) {
	case '\u3099':
		switch {
		case base == 'ウ':
			return 'ヴ', true
		case base == 'ヽ':
			return 'ヾ', true
		case base >= 'ワ' && base <= 'ヲ':
			return base + ('ヷ' - 'ワ'), true
		case strings.ContainsRune("カキクケコサシスセソタチツテトハヒフヘホ", base):
			return base + 1, true
		}
	case '\u309a':
		if strings.ContainsRune("ハヒフヘホ", base) {
			return base + 2, true
		}
	}
	return base, false
}

func foldKatakana(text string) string {
	folded, _ := foldKatakanaOffsets(text, false)
	return folded
}

func foldKatakanaOffsets(text string, trackOffsets bool) (string, []int) {
	if strings.IndexFunc(text, func(r rune) bool {
		return r >= '\uff66' && r <= '\uff9f' || r == '\u3099' || r == '\u309a'
	}) < 0 {
		return text, nil
	}
	runes := []rune(text)
	var out strings.Builder
	out.Grow(len(text))
	var offsets []int
	if trackOffsets {
		offsets = make([]int, 0, len(runes)+1)
	}
	for i := 0; i < len(runes); {
		if trackOffsets {
			offsets = append(offsets, i)
		}
		r := katakanaRune(runes[i])
		i++
		if i < len(runes) {
			if combined, ok := composedKatakana(r, runes[i]); ok {
				r = combined
				i++
			}
		}
		out.WriteRune(r)
	}
	if trackOffsets {
		offsets = append(offsets, len(runes))
	}
	return out.String(), offsets
}
