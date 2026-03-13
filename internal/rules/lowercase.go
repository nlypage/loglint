package rules

import (
	"unicode"
	"unicode/utf8"

	"github.com/nlypage/loglint/internal/message"
	"golang.org/x/tools/go/analysis"
)

type lowercaseRule struct{}

func (lowercaseRule) Name() string {
	return "lowercase"
}

func (lowercaseRule) Check(msg message.Message) (analysis.Diagnostic, bool) {
	r, _ := utf8.DecodeRuneInString(msg.Text)
	if !unicode.IsLetter(r) || unicode.IsLower(r) {
		return analysis.Diagnostic{}, false
	}

	return analysis.Diagnostic{
		Message:        "log message should start with a lowercase letter",
		SuggestedFixes: buildReplaceFix(msg, lowerFirstLetter(msg.Text), "Use lowercase log message"),
	}, true
}
