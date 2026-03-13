package analyzer_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/nlypage/loglint/analyzer"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestConfigDisablesLowercaseRule(t *testing.T) {
	t.Parallel()

	disabled := false

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve test file path")
	}

	testdata := filepath.Join(filepath.Dir(file), "..", "testdata")
	analysistest.Run(t, testdata, analyzer.New(analyzer.Settings{
		Lowercase: &disabled,
	}), "config_disable")
}

func TestConfigAddsCustomSensitivePatterns(t *testing.T) {
	t.Parallel()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve test file path")
	}

	testdata := filepath.Join(filepath.Dir(file), "..", "testdata")
	analysistest.Run(t, testdata, analyzer.New(analyzer.Settings{
		SensitivePatterns: []string{"refresh_token"},
	}), "config_sensitive")
}
