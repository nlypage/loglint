package analyzer_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/nlypage/loglint/analyzer"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve test file path")
	}

	testdata := filepath.Join(filepath.Dir(file), "..", "testdata")
	analysistest.Run(t, testdata, analyzer.Analyzer,
		"lowercase",
		"english",
		"symbols",
		"sensitive",
		"mixed",
		"structured",
		"falsepositives",
	)
}
