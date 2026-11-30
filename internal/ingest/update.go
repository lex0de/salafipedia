// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/update.go

package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"

	"github.com/lex0de/salafipedia/internal/catalog"
)

// CheckVersion is an explicitly invoked metadata request, never a startup job.
func CheckVersion(ctx context.Context, source catalog.Source) (string, error) {
	if err := CheckSource(source); err != nil {
		return "", err
	}
	location, host := "", ""
	switch source.ID {
	case "tanzil-uthmani-hafs":
		location = "https://tanzil.net/download/"
		host = "tanzil.net"
	case "quranenc-hilali-khan":
		location = "https://quranenc.com/api/v1/translations/list/en"
		host = "quranenc.com"
	default:
		return "", ErrPermission
	}
	client := Client(host)
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, "GET", location, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Salafipedia source update check (lex0de@tuta.com)")
	response, err := client.Do(req)
	if err != nil {
		return "", err
	}
	if response.StatusCode != 200 {
		return "", errors.Join(fmt.Errorf("provider metadata HTTP %d; respect Retry-After before another manual check", response.StatusCode), response.Body.Close())
	}
	b, readErr := io.ReadAll(io.LimitReader(response.Body, 1<<20+1))
	if err := errors.Join(readErr, response.Body.Close()); err != nil {
		return "", err
	}
	if len(b) > 1<<20 {
		return "", ErrIntegrity
	}
	if host == "tanzil.net" {
		match := regexp.MustCompile(`(?i)Version[^0-9]{0,64}([0-9]+\.[0-9]+(?:\.[0-9]+)?)`).FindSubmatch(b)
		if len(match) != 2 {
			return "", fmt.Errorf("provider version metadata not recognized")
		}
		return string(match[1]), nil
	}
	var inventory struct {
		Translations []struct{ Key, Version string }
	}
	if err := json.Unmarshal(b, &inventory); err != nil {
		return "", err
	}
	for _, entry := range inventory.Translations {
		if entry.Key == "english_hilali_khan" {
			return entry.Version, nil
		}
	}
	return "", fmt.Errorf("Hilali-Khan edition missing from provider inventory")
}
