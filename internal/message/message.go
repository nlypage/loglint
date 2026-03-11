package message

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/nlypage/loglint/internal/callmatcher"
	"golang.org/x/tools/go/analysis"
)

type Message struct {
	Text string
	Pos  token.Pos
	End  token.Pos
}

func Extract(pass *analysis.Pass, call *callmatcher.Call) (Message, bool) {
	text, expr, ok := extractText(pass.TypesInfo, call)
	if !ok {
		return Message{}, false
	}

	return Message{
		Text: text,
		Pos:  expr.Pos(),
		End:  expr.End(),
	}, true
}

func extractText(info *types.Info, call *callmatcher.Call) (string, ast.Expr, bool) {
	if len(call.Expr.Args) == 0 {
		return "", nil, false
	}

	switch call.Kind {
	case callmatcher.LoggerSlog:
		text, ok := stringValue(info, call.Expr.Args[0])
		return text, call.Expr.Args[0], ok
	case callmatcher.LoggerZap:
		if strings.HasSuffix(call.MethodName, "f") {
			text, ok := formatStringValue(info, call.Expr.Args[0], call.Expr.Args[1:])
			return text, call.Expr.Args[0], ok
		}

		text, ok := stringValue(info, call.Expr.Args[0])
		return text, call.Expr.Args[0], ok
	default:
		return "", nil, false
	}
}

func formatStringValue(info *types.Info, formatExpr ast.Expr, args []ast.Expr) (string, bool) {
	format, ok := stringValue(info, formatExpr)
	if !ok {
		return "", false
	}

	values := make([]any, 0, len(args))
	for _, arg := range args {
		value, ok := argumentValue(info, arg)
		if !ok {
			return "", false
		}

		values = append(values, value)
	}

	return fmt.Sprintf(format, values...), true
}

func argumentValue(info *types.Info, expr ast.Expr) (any, bool) {
	tv, ok := info.Types[expr]
	if ok && tv.Value != nil {
		switch tv.Value.Kind() {
		case constant.String:
			return constantStringValue(tv.Value.ExactString())
		case constant.Int, constant.Float, constant.Bool:
			return tv.Value.ExactString(), true
		}
	}

	if s, ok := stringValue(info, expr); ok {
		return s, true
	}

	return nil, false
}

func stringValue(info *types.Info, expr ast.Expr) (string, bool) {
	if tv, ok := info.Types[expr]; ok && tv.Value != nil && tv.Value.Kind() == constantString {
		return constantStringValue(tv.Value.ExactString())
	}

	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}

		unquoted, err := strconv.Unquote(e.Value)
		if err != nil {
			return "", false
		}

		return unquoted, true
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}

		left, ok := stringValue(info, e.X)
		if !ok {
			return "", false
		}

		right, ok := stringValue(info, e.Y)
		if !ok {
			return "", false
		}

		return left + right, true
	case *ast.CallExpr:
		return "", false
	default:
		return "", false
	}
}

const constantString = constant.String

func constantStringValue(v string) (string, bool) {
	if strings.HasPrefix(v, "\"") {
		unquoted, err := strconv.Unquote(v)
		if err == nil {
			return unquoted, true
		}
	}

	return v, true
}
