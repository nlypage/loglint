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
)

func ExtractFromCall(info *types.Info, call *callmatcher.Call, matcher patterns.SensitiveMatcher) (Message, bool) {
	msgExpr := primaryMessageExpr(call)
	if msgExpr == nil {
		return Message{}, false
	}

	result := inspectExpr(info, msgExpr, matcher)
	if call.Kind == callmatcher.LoggerZap && call.Mode == callmatcher.ModePrintf {
		result = inspectFormatExpr(info, msgExpr, call.Expr.Args[1:], matcher)
	} else if len(call.Expr.Args) > 1 {
		result = mergeInspectResults(result, inspectOperands(info, call.Expr.Args[1:], matcher))
	}

	if !result.hasSignal() {
		return Message{}, false
	}

	reportPos := msgExpr.Pos()
	reportEnd := msgExpr.End()
	fixableLiteral := stringLiteral(msgExpr)
	if fixableLiteral != nil {
		reportPos = fixableLiteral.Pos()
		reportEnd = fixableLiteral.End()
	}

	return Message{
		Text:                result.text,
		HasSensitiveOperand: result.hasSensitiveOperand,
		FixableLiteral:      fixableLiteral,
		Pos:                 reportPos,
		End:                 reportEnd,
	}, true
}

type inspectResult struct {
	text                string
	hasSensitiveOperand bool
}

func (r inspectResult) hasSignal() bool {
	return r.text != "" || r.hasSensitiveOperand
}

func primaryMessageExpr(call *callmatcher.Call) ast.Expr {
	if len(call.Expr.Args) == 0 {
		return nil
	}

	return call.Expr.Args[0]
}

func inspectFormatExpr(info *types.Info, formatExpr ast.Expr, args []ast.Expr, matcher patterns.SensitiveMatcher) inspectResult {
	result := inspectExpr(info, formatExpr, matcher)
	return mergeInspectResults(result, inspectOperands(info, args, matcher))
}

func inspectOperands(info *types.Info, args []ast.Expr, matcher patterns.SensitiveMatcher) inspectResult {
	result := inspectResult{}
	for _, arg := range args {
		result = mergeInspectResults(result, inspectOperandExpr(info, arg, matcher))
	}

	return result
}

func mergeInspectResults(left inspectResult, right inspectResult) inspectResult {
	return inspectResult{
		text:                left.text + right.text,
		hasSensitiveOperand: left.hasSensitiveOperand || right.hasSensitiveOperand,
	}
}

func inspectOperandExpr(info *types.Info, expr ast.Expr, matcher patterns.SensitiveMatcher) inspectResult {
	if text, ok := stringValue(info, expr); ok {
		return inspectResult{
			text:                text,
			hasSensitiveOperand: matcher.IdentifierLooksSensitive(text),
		}
	}

	switch e := expr.(type) {
	case *ast.CallExpr:
		result := inspectExpr(info, e, matcher)
		for _, arg := range e.Args {
			result = mergeInspectResults(result, inspectOperandExpr(info, arg, matcher))
		}

		return result
	case *ast.CompositeLit:
		result := inspectResult{}
		for _, elt := range e.Elts {
			result = mergeInspectResults(result, inspectOperandExpr(info, elt, matcher))
		}

		return result
	case *ast.KeyValueExpr:
		return mergeInspectResults(
			inspectOperandExpr(info, e.Key, matcher),
			inspectOperandExpr(info, e.Value, matcher),
		)
	case *ast.UnaryExpr:
		return inspectOperandExpr(info, e.X, matcher)
	case *ast.BinaryExpr, *ast.Ident, *ast.SelectorExpr, *ast.ParenExpr:
		return inspectExpr(info, expr, matcher)
	default:
		return inspectResult{}
	}
}

func inspectExpr(info *types.Info, expr ast.Expr, matcher patterns.SensitiveMatcher) inspectResult {
	if text, ok := stringValue(info, expr); ok {
		return inspectResult{text: text}
	}

	switch e := expr.(type) {
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return inspectResult{}
		}

		left := inspectExpr(info, e.X, matcher)
		right := inspectExpr(info, e.Y, matcher)

		return inspectResult{
			text:                left.text + right.text,
			hasSensitiveOperand: left.hasSensitiveOperand || right.hasSensitiveOperand,
		}
	case *ast.CallExpr:
		if isFmtSprintf(info, e) && len(e.Args) > 0 {
			return inspectFormatExpr(info, e.Args[0], e.Args[1:], matcher)
		}

		return inspectResult{}
	case *ast.Ident:
		return inspectResult{hasSensitiveOperand: matcher.IdentifierLooksSensitive(e.Name)}
	case *ast.SelectorExpr:
		return inspectResult{hasSensitiveOperand: matcher.IdentifierLooksSensitive(e.Sel.Name)}
	case *ast.ParenExpr:
		return inspectExpr(info, e.X, matcher)
	default:
		return inspectResult{}
	}
}

func stringValue(info *types.Info, expr ast.Expr) (string, bool) {
	if tv, ok := info.Types[expr]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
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
	default:
		return "", false
	}
}

func constantStringValue(v string) (string, bool) {
	if strings.HasPrefix(v, "\"") {
		unquoted, err := strconv.Unquote(v)
		if err == nil {
			return unquoted, true
		}
	}

	return v, true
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

func stringLiteral(expr ast.Expr) *ast.BasicLit {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return nil
	}

	return lit
}
