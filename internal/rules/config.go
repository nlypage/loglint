package rules

type Config struct {
	LowercaseEnabled  bool
	EnglishEnabled    bool
	SymbolsEnabled    bool
	SensitiveEnabled  bool
	SensitivePatterns []string
}
