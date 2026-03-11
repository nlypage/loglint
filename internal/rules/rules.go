package rules

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nlypage/loglint/internal/message"
	"github.com/nlypage/loglint/internal/patterns"
	"golang.org/x/tools/go/analysis"
)

type Rule interface {
	Name() string
	Check(message.Message) (analysis.Diagnostic, bool)
}

func All() []Rule {
	return []Rule{
		lowercaseRule{},
		englishRule{},
		symbolsRule{},
		sensitiveRule{},
	}
}

type lowercaseRule struct{}

func (lowercaseRule) Name() string {
	return "lowercase"
}

func (lowercaseRule) Check(msg message.Message) (analysis.Diagnostic, bool) {
	r, _ := utf8.DecodeRuneInString(msg.Text)
	if !unicode.IsLetter(r) {
		return analysis.Diagnostic{}, false
	}

	if unicode.IsLower(r) {
		return analysis.Diagnostic{}, false
	}

	return analysis.Diagnostic{
		Message:        "log message should start with a lowercase letter",
		SuggestedFixes: buildReplaceFix(msg, lowerFirstLetter(msg.Text), "Use lowercase log message"),
	}, true
}

type englishRule struct{}

func (englishRule) Name() string {
	return "english"
}

func (englishRule) Check(msg message.Message) (analysis.Diagnostic, bool) {
	for _, r := range msg.Text {
		if unicode.IsLetter(r) && r > unicode.MaxASCII {
			return analysis.Diagnostic{
				Message: "log message should contain English text only",
			}, true
		}
	}

	return analysis.Diagnostic{}, false
}

type symbolsRule struct{}

func (symbolsRule) Name() string {
	return "symbols"
}

func (symbolsRule) Check(msg message.Message) (analysis.Diagnostic, bool) {
	if hasDisallowedSymbols(msg.Text) {
		fixed := sanitizeSymbols(msg.Text)

		return analysis.Diagnostic{
			Message:        "log message should not contain decorative symbols or emoji",
			SuggestedFixes: buildReplaceFix(msg, fixed, "Remove decorative symbols from log message"),
		}, true
	}

	return analysis.Diagnostic{}, false
}

type sensitiveRule struct{}

func (sensitiveRule) Name() string {
	return "sensitive"
}

func (sensitiveRule) Check(msg message.Message) (analysis.Diagnostic, bool) {
	if msg.Sensitive || patterns.ContainsSensitiveMarker(msg.Text) {
		return analysis.Diagnostic{
			Message: "log message may expose sensitive data",
		}, true
	}

	return analysis.Diagnostic{}, false
}

func buildReplaceFix(msg message.Message, replacement string, description string) []analysis.SuggestedFix {
	if msg.Literal == nil || replacement == "" || replacement == msg.Text {
		return nil
	}

	return []analysis.SuggestedFix{
		{
			Message: description,
			TextEdits: []analysis.TextEdit{
				{
					Pos:     msg.Literal.Pos(),
					End:     msg.Literal.End(),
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
