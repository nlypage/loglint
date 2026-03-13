package rules

import (
	"unicode"

	"github.com/nlypage/loglint/internal/message"
	"golang.org/x/tools/go/analysis"
)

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
