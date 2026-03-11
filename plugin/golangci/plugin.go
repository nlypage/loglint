package golangci

import (
	"github.com/golangci/plugin-module-register/register"
	"github.com/nlypage/loglint/analyzer"
	"golang.org/x/tools/go/analysis"
)

type Plugin struct{}

func (Plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{analyzer.Analyzer}, nil
}

func (Plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}

func New(any) (register.LinterPlugin, error) {
	return Plugin{}, nil
}

func init() {
	register.Plugin(analyzer.Name, New)
}
