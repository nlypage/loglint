package analyzer

import "github.com/nlypage/loglint/internal/rules"

type Settings struct {
	Lowercase         *bool    `json:"lowercase" mapstructure:"lowercase"`
	English           *bool    `json:"english" mapstructure:"english"`
	Symbols           *bool    `json:"symbols" mapstructure:"symbols"`
	Sensitive         *bool    `json:"sensitive" mapstructure:"sensitive"`
	SensitivePatterns []string `json:"sensitive-patterns" mapstructure:"sensitive-patterns"`
}

func (s Settings) resolve() rules.Config {
	return rules.Config{
		LowercaseEnabled:  boolOrDefault(s.Lowercase, true),
		EnglishEnabled:    boolOrDefault(s.English, true),
		SymbolsEnabled:    boolOrDefault(s.Symbols, true),
		SensitiveEnabled:  boolOrDefault(s.Sensitive, true),
		SensitivePatterns: append([]string(nil), s.SensitivePatterns...),
	}
}

func boolOrDefault(v *bool, fallback bool) bool {
	if v == nil {
		return fallback
	}

	return *v
}
