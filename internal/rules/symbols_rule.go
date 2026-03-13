package rules

import (
	"github.com/nlypage/loglint/internal/message"
	"golang.org/x/tools/go/analysis"
)

type symbolsRule struct{}

func (symbolsRule) Name() string {
	return "symbols"
}

func (symbolsRule) Check(msg message.Message) (analysis.Diagnostic, bool) {
	if !hasDisallowedSymbols(msg.Text) {
		return analysis.Diagnostic{}, false
	}

	return analysis.Diagnostic{
		Message:        "log message should not contain decorative symbols or emoji",
		SuggestedFixes: buildReplaceFix(msg, sanitizeSymbols(msg.Text), "Remove decorative symbols from log message"),
	}, true
}
