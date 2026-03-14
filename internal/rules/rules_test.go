package rules

import (
	"go/ast"
	"go/token"
	"testing"

	"github.com/nlypage/loglint/internal/message"
	"github.com/nlypage/loglint/internal/patterns"
)

func TestLowercaseRuleSuggestedFix(t *testing.T) {
	t.Parallel()

	rule := lowercaseRule{}
	msg := message.Message{
		Text:           "Starting server",
		FixableLiteral: stringLiteral(token.Pos(10), token.Pos(27)),
	}

	diag, ok := rule.Check(msg)
	if !ok {
		t.Fatal("expected diagnostic")
	}

	if len(diag.SuggestedFixes) != 1 {
		t.Fatalf("expected 1 suggested fix, got %d", len(diag.SuggestedFixes))
	}

	if got := string(diag.SuggestedFixes[0].TextEdits[0].NewText); got != "\"starting server\"" {
		t.Fatalf("unexpected replacement: %s", got)
	}
}

func TestSymbolsRuleSuggestedFix(t *testing.T) {
	t.Parallel()

	rule := symbolsRule{}
	msg := message.Message{
		Text:           "server started!!! 🚀",
		FixableLiteral: stringLiteral(token.Pos(10), token.Pos(32)),
	}

	diag, ok := rule.Check(msg)
	if !ok {
		t.Fatal("expected diagnostic")
	}

	if len(diag.SuggestedFixes) != 1 {
		t.Fatalf("expected 1 suggested fix, got %d", len(diag.SuggestedFixes))
	}

	if got := string(diag.SuggestedFixes[0].TextEdits[0].NewText); got != "\"server started\"" {
		t.Fatalf("unexpected replacement: %s", got)
	}
}

func TestSensitiveRuleDoesNotFlagSafeStatusMessage(t *testing.T) {
	t.Parallel()

	rule := sensitiveRule{matcher: patterns.NewSensitiveMatcher(nil)}
	msg := message.Message{
		Text: "token validated",
	}

	if _, ok := rule.Check(msg); ok {
		t.Fatal("did not expect diagnostic")
	}
}

func stringLiteral(pos token.Pos, _ token.Pos) *ast.BasicLit {
	return &ast.BasicLit{
		Kind:     token.STRING,
		ValuePos: pos,
		Value:    "\"placeholder\"",
	}
}
