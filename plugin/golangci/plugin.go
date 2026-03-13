package golangci

import (
	"github.com/golangci/plugin-module-register/register"
	"github.com/nlypage/loglint/analyzer"
	"golang.org/x/tools/go/analysis"
)

type Plugin struct {
	settings analyzer.Settings
}

func (Plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}

func (p Plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{analyzer.New(p.settings)}, nil
}

func New(raw any) (register.LinterPlugin, error) {
	settings, err := register.DecodeSettings[analyzer.Settings](raw)
	if err != nil {
		return nil, err
	}

	return Plugin{settings: settings}, nil
}

func init() {
	register.Plugin(analyzer.Name, New)
}
