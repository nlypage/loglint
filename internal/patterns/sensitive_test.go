package patterns

import "testing"

func TestSensitiveMatcherRecognizesNormalizedMarkers(t *testing.T) {
	t.Parallel()

	matcher := NewSensitiveMatcher([]string{"refresh_token"})

	if !matcher.ContainsSensitiveMarker("refresh token: redacted") {
		t.Fatal("expected normalized marker to be recognized")
	}

	if !matcher.IdentifierLooksSensitive("refreshToken") {
		t.Fatal("expected normalized identifier to be recognized")
	}
}
