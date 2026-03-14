package patterns

import "strings"

type SensitiveMatcher struct {
	identifiers []string
	markers     []string
}

func NewSensitiveMatcher(extraPatterns []string) SensitiveMatcher {
	identifiers := append([]string(nil), defaultSensitiveIdentifiers...)
	markers := append([]string(nil), defaultSensitiveMarkers...)

	for _, pattern := range extraPatterns {
		normalized := strings.TrimSpace(pattern)
		if normalized == "" {
			continue
		}

		identifiers = append(identifiers, normalized)
		markers = append(markers, markerVariants(normalized)...)
	}

	return SensitiveMatcher{
		identifiers: identifiers,
		markers:     markers,
	}
}

func (m SensitiveMatcher) IdentifierLooksSensitive(name string) bool {
	normalized := normalizeIdentifier(name)
	for _, candidate := range m.identifiers {
		if strings.Contains(normalized, normalizeIdentifier(candidate)) {
			return true
		}
	}

	return false
}

func (m SensitiveMatcher) ContainsSensitiveMarker(text string) bool {
	lower := strings.ToLower(text)
	for _, marker := range m.markers {
		if strings.Contains(lower, marker) {
			return true
		}
	}

	return false
}

var defaultSensitiveIdentifiers = []string{
	"password",
	"passwd",
	"token",
	"secret",
	"apikey",
	"api_key",
	"jwt",
	"credential",
	"credentials",
	"session",
}

var defaultSensitiveMarkers = []string{
	"password:",
	"password =",
	"password=",
	"password is",
	"passwd:",
	"passwd =",
	"passwd=",
	"token:",
	"token =",
	"token=",
	"secret:",
	"secret =",
	"secret=",
	"api key:",
	"api key =",
	"api key=",
	"api_key:",
	"api_key =",
	"api_key=",
	"apikey:",
	"apikey =",
	"apikey=",
	"jwt:",
	"jwt =",
	"jwt=",
	"credential:",
	"credential =",
	"credential=",
	"credentials:",
	"credentials =",
	"credentials=",
	"session:",
	"session =",
	"session=",
}

func markerVariants(pattern string) []string {
	lower := strings.ToLower(strings.TrimSpace(pattern))
	spaceNormalized := strings.NewReplacer("_", " ", "-", " ").Replace(lower)
	compact := normalizeIdentifier(lower)

	return []string{
		lower + ":",
		lower + " =",
		lower + "=",
		lower + " is",
		spaceNormalized + ":",
		spaceNormalized + " =",
		spaceNormalized + "=",
		spaceNormalized + " is",
		compact + ":",
		compact + " =",
		compact + "=",
		compact + " is",
	}
}

func normalizeIdentifier(name string) string {
	replacer := strings.NewReplacer("-", "", "_", "", ".", "", " ", "")
	return replacer.Replace(strings.ToLower(name))
}
