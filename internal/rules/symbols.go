package rules

func hasDisallowedSymbols(text string) bool {
	if text == "" {
		return false
	}

	if containsRepeatedPunctuation(text) {
		return true
	}

	for _, r := range text {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			return true
		case isEmojiRune(r):
			return true
		case isDecorativeASCII(r):
			return true
		}
	}

	return false
}

func containsRepeatedPunctuation(text string) bool {
	return containsRepeatedRune(text, '!') || containsRepeatedRune(text, '?') || containsRepeatedRune(text, '.')
}

func containsRepeatedRune(text string, target rune) bool {
	count := 0
	for _, r := range text {
		if r == target {
			count++
			if count >= 3 {
				return true
			}

			continue
		}

		count = 0
	}

	return false
}

func isEmojiRune(r rune) bool {
	switch {
	case r >= 0x1F300 && r <= 0x1F5FF:
		return true
	case r >= 0x1F600 && r <= 0x1F64F:
		return true
	case r >= 0x1F680 && r <= 0x1F6FF:
		return true
	case r >= 0x1F900 && r <= 0x1F9FF:
		return true
	case r >= 0x2600 && r <= 0x26FF:
		return true
	case r >= 0x2700 && r <= 0x27BF:
		return true
	default:
		return false
	}
}

func isDecorativeASCII(r rune) bool {
	switch r {
	case '@', '#', '$', '^', '&', '*', '~', '`':
		return true
	default:
		return false
	}
}
