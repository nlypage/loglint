package rules

import (
	"github.com/nlypage/loglint/internal/message"
	"github.com/nlypage/loglint/internal/patterns"
	"golang.org/x/tools/go/analysis"
)

type Rule interface {
	Name() string
	Check(message.Message) (analysis.Diagnostic, bool)
}

func All(config Config, matcher patterns.SensitiveMatcher) []Rule {
	all := make([]Rule, 0, 4)

	if config.LowercaseEnabled {
		all = append(all, lowercaseRule{})
	}
	if config.EnglishEnabled {
		all = append(all, englishRule{})
	}
	if config.SymbolsEnabled {
		all = append(all, symbolsRule{})
	}
	if config.SensitiveEnabled {
		all = append(all, sensitiveRule{matcher: matcher})
	}

	return all
}
