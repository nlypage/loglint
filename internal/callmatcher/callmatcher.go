package callmatcher

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

type LoggerKind string
type MessageMode string

const (
	LoggerSlog LoggerKind = "slog"
	LoggerZap  LoggerKind = "zap"
)

const (
	ModePlain  MessageMode = "plain"
	ModePrintf MessageMode = "printf"
)

type Call struct {
	Expr       *ast.CallExpr
	Kind       LoggerKind
	MethodName string
	Mode       MessageMode
}

type loggerSpec struct {
	Kind         LoggerKind
	PackagePath  string
	ReceiverName string
	Mode         MessageMode
	Methods      map[string]struct{}
}

var loggerSpecs = []loggerSpec{
	newSpec(LoggerSlog, "log/slog", "", ModePlain, "Debug", "Info", "Warn", "Error"),
	newSpec(LoggerSlog, "log/slog", "Logger", ModePlain, "Debug", "Info", "Warn", "Error"),
	newSpec(LoggerZap, "go.uber.org/zap", "Logger", ModePlain, "Debug", "Info", "Warn", "Error", "DPanic", "Panic", "Fatal"),
	newSpec(LoggerZap, "go.uber.org/zap", "SugaredLogger", ModePlain, "Debug", "Info", "Warn", "Error", "DPanic", "Panic", "Fatal", "Debugw", "Infow", "Warnw", "Errorw", "DPanicw", "Panicw", "Fatalw", "Debugln", "Infoln", "Warnln", "Errorln", "DPanicln", "Panicln", "Fatalln"),
	newSpec(LoggerZap, "go.uber.org/zap", "SugaredLogger", ModePrintf, "Debugf", "Infof", "Warnf", "Errorf", "DPanicf", "Panicf", "Fatalf"),
}

func newSpec(kind LoggerKind, packagePath string, receiverName string, mode MessageMode, methods ...string) loggerSpec {
	set := make(map[string]struct{}, len(methods))
	for _, method := range methods {
		set[method] = struct{}{}
	}

	return loggerSpec{
		Kind:         kind,
		PackagePath:  packagePath,
		ReceiverName: receiverName,
		Mode:         mode,
		Methods:      set,
	}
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

	if selection := info.Selections[sel]; selection != nil {
		fn, ok := selection.Obj().(*types.Func)
		if !ok {
			return nil, false
		}

		return matchSpec(call, fn.Name(), specForMethod(selection.Recv(), fn.Name()))
	}

	obj, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok || obj.Pkg() == nil {
		return nil, false
	}

	return matchSpec(call, obj.Name(), specForPackageFunction(obj.Pkg().Path(), obj.Name()))
}

func matchSpec(call *ast.CallExpr, methodName string, spec *loggerSpec) (*Call, bool) {
	if spec == nil {
		return nil, false
	}

	return &Call{
		Expr:       call,
		Kind:       spec.Kind,
		MethodName: methodName,
		Mode:       spec.Mode,
	}, true
}

func specForPackageFunction(pkgPath string, methodName string) *loggerSpec {
	for i := range loggerSpecs {
		spec := &loggerSpecs[i]
		if spec.ReceiverName != "" {
			continue
		}

		if spec.PackagePath == pkgPath && hasMethod(spec, methodName) {
			return spec
		}
	}

	return nil
}

func specForMethod(recv types.Type, methodName string) *loggerSpec {
	named := derefNamed(recv)
	if named == nil || named.Obj() == nil || named.Obj().Pkg() == nil {
		return nil
	}

	pkgPath := named.Obj().Pkg().Path()
	typeName := named.Obj().Name()

	for i := range loggerSpecs {
		spec := &loggerSpecs[i]
		if spec.ReceiverName == "" {
			continue
		}

		if spec.PackagePath == pkgPath && spec.ReceiverName == typeName && hasMethod(spec, methodName) {
			return spec
		}
	}

	return nil
}

func hasMethod(spec *loggerSpec, methodName string) bool {
	_, ok := spec.Methods[methodName]
	return ok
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
