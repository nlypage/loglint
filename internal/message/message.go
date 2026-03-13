package message

import (
	"go/ast"
	"go/token"

	"github.com/nlypage/loglint/internal/callmatcher"
	"github.com/nlypage/loglint/internal/patterns"
	"golang.org/x/tools/go/analysis"
)

type Message struct {
	Text                string
	HasSensitiveOperand bool
	FixableLiteral      *ast.BasicLit
	Pos                 token.Pos
	End                 token.Pos
}

func Extract(pass *analysis.Pass, call *callmatcher.Call, matcher patterns.SensitiveMatcher) (Message, bool) {
	extracted, ok := ExtractFromCall(pass.TypesInfo, call, matcher)
	if !ok {
		return Message{}, false
	}

	return Message{
		Text:                extracted.Text,
		HasSensitiveOperand: extracted.HasSensitiveOperand,
		FixableLiteral:      extracted.FixableLiteral,
		Pos:                 extracted.Expr.Pos(),
		End:                 extracted.Expr.End(),
	}, true
}
