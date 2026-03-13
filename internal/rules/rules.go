package rules

import (
	"github.com/nlypage/loglint/internal/message"
	"golang.org/x/tools/go/analysis"
)

type Rule interface {
	Name() string
	Check(message.Message) (analysis.Diagnostic, bool)
}

var all = []Rule{
	lowercaseRule{},
	englishRule{},
	symbolsRule{},
	sensitiveRule{},
}

func All() []Rule {
	return all
}
