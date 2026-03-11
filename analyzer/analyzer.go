package analyzer

import (
	"fmt"

	"github.com/nlypage/loglint/internal/callmatcher"
	"github.com/nlypage/loglint/internal/message"
	"github.com/nlypage/loglint/internal/rules"
	"golang.org/x/tools/go/analysis"
)

const Name = "loglint"

var Analyzer = &analysis.Analyzer{
	Name: Name,
	Doc:  "reports log messages that violate formatting and safety rules",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		callmatcher.InspectFile(pass, file, func(call *callmatcher.Call) {
			msg, ok := message.Extract(pass, call)
			if !ok {
				return
			}

			for _, rule := range rules.All() {
				diag, ok := rule.Check(msg)
				if !ok {
					continue
				}

				diag.Pos = msg.Pos
				diag.End = msg.End
				diag.Message = fmt.Sprintf("%s: %s", rule.Name(), diag.Message)
				pass.Report(diag)
			}
		})
	}

	return nil, nil
}
