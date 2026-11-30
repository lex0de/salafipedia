// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/citation/quran.go

package citation

import (
	"fmt"
	"net/url"
	"strings"
)

// Quran identifies the edition and release actually displayed, never a guessed page.
func Quran(base, name string, surah, first, last int, edition, version, release, provider, role, translators string) string {
	locator := fmt.Sprintf("%d:%d", surah, first)
	if last != first {
		locator += fmt.Sprintf("-%d", last)
	}
	parameters := url.Values{"edition": {edition}, "release": {release}}
	if last != first {
		parameters.Set("end", fmt.Sprint(last))
	}
	link := fmt.Sprintf("%s/quran/%d/%d?%s", strings.TrimSuffix(base, "/"), surah, first, parameters.Encode())
	translator := ""
	if translators != "" {
		translator = " Translators: " + translators + "."
	}
	return fmt.Sprintf("Quran, %s %s. %s; edition %s; version %s; release %s. Source: %s.%s %s", name, locator, role, edition, version, release, provider, translator, link)
}
