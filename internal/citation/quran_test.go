// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/citation/quran_test.go

package citation

import (
	"strings"
	"testing"
)

func TestQuranCitationPinsVersionAndRange(t *testing.T) {
	actual := Quran("https://library.example", "Al-Ikhlaas", 112, 1, 4, "edition-a", "1.2", "release-a", "provider", "translation", "SYNTHETIC translator")
	for _, field := range []string{"112:1-4", "edition-a", "version 1.2", "release-a", "SYNTHETIC translator", "https://library.example/quran/112/1?edition=edition-a&end=4&release=release-a"} {
		if !strings.Contains(actual, field) {
			t.Fatal("missing", field, actual)
		}
	}
	unknown := Quran("https://library.example", "Al-Ikhlaas", 112, 1, 1, "edition-a", "unknown", "release-a", "provider", "arabic", "")
	if strings.Contains(unknown, "Translators:") || strings.Contains(unknown, "page") {
		t.Fatal("invented attribution", unknown)
	}
}
