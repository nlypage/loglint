package callmatcher

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type LoggerKind string

const (
	LoggerUnknown LoggerKind = ""
	LoggerSlog    LoggerKind = "slog"
	LoggerZap     LoggerKind = "zap"
)

type Call struct {
	Expr       *ast.CallExpr
	Kind       LoggerKind
	MethodName string
}

func InspectFile(pass *analysis.Pass, file *ast.File, visit func(*Call)) {
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}

		matched, ok := Match(pass.TypesInfo, call)
		if !ok {
			return true
		}

		visit(matched)
		return true
	})
}

func Match(info *types.Info, call *ast.CallExpr) (*Call, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}

	selection := info.Selections[sel]
	if selection == nil {
		return matchPackageFunction(info, call, sel)
	}

	fn, ok := selection.Obj().(*types.Func)
	if !ok {
		return nil, false
	}

	recv := selection.Recv()
	if recv == nil {
		return nil, false
	}

	kind, ok := matchMethod(recv, fn.Name())
	if !ok {
		return nil, false
	}

	return &Call{
		Expr:       call,
		Kind:       kind,
		MethodName: fn.Name(),
	}, true
}

func matchPackageFunction(info *types.Info, call *ast.CallExpr, sel *ast.SelectorExpr) (*Call, bool) {
	obj, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok {
		return nil, false
	}

	pkg := obj.Pkg()
	if pkg == nil {
		return nil, false
	}

	if pkg.Path() == "log/slog" && isSlogMethod(obj.Name()) {
		return &Call{
			Expr:       call,
			Kind:       LoggerSlog,
			MethodName: obj.Name(),
		}, true
	}

	return nil, false
}

func matchMethod(recv types.Type, method string) (LoggerKind, bool) {
	named := derefNamed(recv)
	if named == nil || named.Obj() == nil || named.Obj().Pkg() == nil {
		return LoggerUnknown, false
	}

	switch pkgPath := named.Obj().Pkg().Path(); pkgPath {
	case "log/slog":
		if named.Obj().Name() == "Logger" && isSlogMethod(method) {
			return LoggerSlog, true
		}
	case "go.uber.org/zap":
		switch named.Obj().Name() {
		case "Logger":
			if isZapMethod(method) {
				return LoggerZap, true
			}
		case "SugaredLogger":
			if isSugaredZapMethod(method) {
				return LoggerZap, true
			}
		}
	}

	return LoggerUnknown, false
}

func derefNamed(t types.Type) *types.Named {
	for {
		ptr, ok := t.(*types.Pointer)
		if !ok {
			break
		}

		t = ptr.Elem()
	}

	named, _ := t.(*types.Named)
	return named
}

func isSlogMethod(name string) bool {
	switch name {
	case "Debug", "Info", "Warn", "Error":
		return true
	default:
		return false
	}
}

func isZapMethod(name string) bool {
	switch name {
	case "Debug", "Info", "Warn", "Error", "DPanic", "Panic", "Fatal":
		return true
	default:
		return false
	}
}

func isSugaredZapMethod(name string) bool {
	if isZapMethod(name) {
		return true
	}

	for _, prefix := range []string{"Debug", "Info", "Warn", "Error", "DPanic", "Panic", "Fatal"} {
		if strings.HasPrefix(name, prefix) {
			switch strings.TrimPrefix(name, prefix) {
			case "f", "w", "ln":
				return true
			}
		}
	}

	return false
}
