package rules

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nlypage/loglint/internal/message"
	"golang.org/x/tools/go/analysis"
)

func buildReplaceFix(msg message.Message, replacement string, description string) []analysis.SuggestedFix {
	if msg.FixableLiteral == nil || replacement == "" || replacement == msg.Text {
		return nil
	}

	return []analysis.SuggestedFix{
		{
			Message: description,
			TextEdits: []analysis.TextEdit{
				{
					Pos:     msg.FixableLiteral.Pos(),
					End:     msg.FixableLiteral.End(),
					NewText: []byte(strconv.Quote(replacement)),
				},
			},
		},
	}
}

func lowerFirstLetter(text string) string {
	r, size := utf8.DecodeRuneInString(text)
	if r == utf8.RuneError && size == 0 {
		return text
	}

	return string(unicode.ToLower(r)) + text[size:]
}

func sanitizeSymbols(text string) string {
	var b strings.Builder
	prevSpace := false

	for _, r := range text {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			if !prevSpace && b.Len() > 0 {
				b.WriteByte(' ')
				prevSpace = true
			}
		case isEmojiRune(r), isDecorativeASCII(r):
			continue
		default:
			b.WriteRune(r)
			prevSpace = r == ' '
		}
	}

	cleaned := b.String()
	cleaned = stripRepeatedPunctuation(cleaned, '!')
	cleaned = stripRepeatedPunctuation(cleaned, '?')
	cleaned = stripRepeatedPunctuation(cleaned, '.')
	cleaned = strings.Join(strings.Fields(cleaned), " ")

	return strings.TrimSpace(cleaned)
}

func stripRepeatedPunctuation(text string, target rune) string {
	var b strings.Builder
	run := make([]rune, 0, 4)

	flush := func() {
		if len(run) > 0 && len(run) < 3 {
			for _, r := range run {
				b.WriteRune(r)
			}
		}
		run = run[:0]
	}

	for _, r := range text {
		if r == target {
			run = append(run, r)
			continue
		}

		flush()
		b.WriteRune(r)
	}

	flush()
	return b.String()
}
