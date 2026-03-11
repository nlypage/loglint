package rules

import (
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
		Message: "log message should start with a lowercase letter",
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
		return analysis.Diagnostic{
			Message: "log message should not contain decorative symbols or emoji",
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
