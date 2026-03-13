package rules

import (
	"github.com/nlypage/loglint/internal/message"
	"github.com/nlypage/loglint/internal/patterns"
	"golang.org/x/tools/go/analysis"
)

type sensitiveRule struct{}

func (sensitiveRule) Name() string {
	return "sensitive"
}

func (sensitiveRule) Check(msg message.Message) (analysis.Diagnostic, bool) {
	if msg.HasSensitiveOperand || patterns.ContainsSensitiveMarker(msg.Text) {
		return analysis.Diagnostic{
			Message: "log message may expose sensitive data",
		}, true
	}

	return analysis.Diagnostic{}, false
}
