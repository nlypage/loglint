package patterns

import "strings"

var sensitiveIdentifiers = []string{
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

var sensitiveMarkers = []string{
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

func IdentifierLooksSensitive(name string) bool {
	normalized := normalizeIdentifier(name)
	for _, candidate := range sensitiveIdentifiers {
		if strings.Contains(normalized, normalizeIdentifier(candidate)) {
			return true
		}
	}

	return false
}

func ContainsSensitiveMarker(text string) bool {
	lower := strings.ToLower(text)
	for _, marker := range sensitiveMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}

	return false
}

func normalizeIdentifier(name string) string {
	replacer := strings.NewReplacer("-", "", "_", "", ".", "", " ", "")
	return replacer.Replace(strings.ToLower(name))
}
