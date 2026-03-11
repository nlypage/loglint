package message

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/nlypage/loglint/internal/callmatcher"
	"github.com/nlypage/loglint/internal/patterns"
	"golang.org/x/tools/go/analysis"
)

type Message struct {
	Text      string
	Sensitive bool
	Literal   *ast.BasicLit
	Pos       token.Pos
	End       token.Pos
}

func Extract(pass *analysis.Pass, call *callmatcher.Call) (Message, bool) {
	info, expr, ok := extractInfo(pass.TypesInfo, call)
	if !ok {
		return Message{}, false
	}

	return Message{
		Text:      info.text,
		Sensitive: info.sensitive,
		Literal:   literalOf(expr),
		Pos:       expr.Pos(),
		End:       expr.End(),
	}, true
}

type expressionInfo struct {
	text      string
	sensitive bool
}

func extractInfo(info *types.Info, call *callmatcher.Call) (expressionInfo, ast.Expr, bool) {
	if len(call.Expr.Args) == 0 {
		return expressionInfo{}, nil, false
	}

	switch call.Kind {
	case callmatcher.LoggerSlog:
		msgInfo := inspectExpr(info, call.Expr.Args[0])
		return msgInfo, call.Expr.Args[0], msgInfo.hasSignal()
	case callmatcher.LoggerZap:
		if strings.HasSuffix(call.MethodName, "f") {
			msgInfo := inspectFormatCall(info, call.Expr.Args[0], call.Expr.Args[1:])
			return msgInfo, call.Expr.Args[0], msgInfo.hasSignal()
		}

		msgInfo := inspectExpr(info, call.Expr.Args[0])
		return msgInfo, call.Expr.Args[0], msgInfo.hasSignal()
	default:
		return expressionInfo{}, nil, false
	}
}

func (i expressionInfo) hasSignal() bool {
	return i.text != "" || i.sensitive
}

func inspectFormatCall(info *types.Info, formatExpr ast.Expr, args []ast.Expr) expressionInfo {
	msgInfo := inspectExpr(info, formatExpr)
	for _, arg := range args {
		msgInfo.sensitive = msgInfo.sensitive || inspectExpr(info, arg).sensitive
	}

	return msgInfo
}

func inspectExpr(info *types.Info, expr ast.Expr) expressionInfo {
	if text, ok := stringValue(info, expr); ok {
		return expressionInfo{text: text}
	}

	switch e := expr.(type) {
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return expressionInfo{}
		}

		left := inspectExpr(info, e.X)
		right := inspectExpr(info, e.Y)

		return expressionInfo{
			text:      left.text + right.text,
			sensitive: left.sensitive || right.sensitive,
		}
	case *ast.CallExpr:
		if isFmtSprintf(info, e) && len(e.Args) > 0 {
			return inspectFormatCall(info, e.Args[0], e.Args[1:])
		}

		return expressionInfo{}
	case *ast.Ident:
		return expressionInfo{sensitive: patterns.IdentifierLooksSensitive(e.Name)}
	case *ast.SelectorExpr:
		return expressionInfo{sensitive: patterns.IdentifierLooksSensitive(e.Sel.Name)}
	case *ast.ParenExpr:
		return inspectExpr(info, e.X)
	default:
		return expressionInfo{}
	}
}

func isFmtSprintf(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	obj, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok || obj.Pkg() == nil {
		return false
	}

	return obj.Pkg().Path() == "fmt" && obj.Name() == "Sprintf"
}

func literalOf(expr ast.Expr) *ast.BasicLit {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return nil
	}

	return lit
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
