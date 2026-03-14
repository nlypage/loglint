package analyzer

import (
	"fmt"

	"github.com/nlypage/loglint/internal/callmatcher"
	"github.com/nlypage/loglint/internal/message"
	"github.com/nlypage/loglint/internal/patterns"
	"github.com/nlypage/loglint/internal/rules"
	"golang.org/x/tools/go/analysis"
)

const Name = "loglint"
const URL = "https://github.com/nlypage/loglint"

var Analyzer = New(Settings{})

func New(settings Settings) *analysis.Analyzer {
	config := settings.resolve()
	sensitiveMatcher := patterns.NewSensitiveMatcher(config.SensitivePatterns)
	enabledRules := rules.All(config, sensitiveMatcher)

	return &analysis.Analyzer{
		Name: Name,
		Doc:  "reports log messages that violate formatting and safety rules",
		URL:  URL,
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				callmatcher.InspectFile(pass, file, func(call *callmatcher.Call) {
					msg, ok := message.Extract(pass, call, sensitiveMatcher)
					if !ok {
						return
					}

					for _, rule := range enabledRules {
						diag, ok := rule.Check(msg)
						if !ok {
							continue
						}

						diag.Pos = msg.Pos
						diag.End = msg.End
						diag.Category = "loglint/" + rule.Name()
						diag.Message = fmt.Sprintf("%s: %s", rule.Name(), diag.Message)
						pass.Report(diag)
					}
				})
			}

			return nil, nil
		},
	}
}
