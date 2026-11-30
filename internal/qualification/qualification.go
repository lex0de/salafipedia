// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/qualification/qualification.go

// Package qualification contains isolated M1a experiments, not application APIs.
package qualification

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// normalize creates a search projection; callers retain the original separately.
func normalize(original string) string {
	var result strings.Builder
	latin := false
	for _, character := range norm.NFD.String(original) {
		switch {
		case character == '\u0640', arabicSearchMark(character):
			continue
		case unicode.IsMark(character) && latin:
			continue
		case character >= '\u0660' && character <= '\u0669':
			character = '0' + character - '\u0660'
		case character >= '\u06f0' && character <= '\u06f9':
			character = '0' + character - '\u06f0'
		case character == '\u2018', character == '\u2019', character == '\u02bc':
			character = '\''
		}
		if !unicode.IsMark(character) {
			latin = unicode.In(character, unicode.Latin)
		}
		result.WriteRune(unicode.ToLower(character))
	}
	return norm.NFC.String(result.String())
}

func arabicSearchMark(character rune) bool {
	return character >= '\u0610' && character <= '\u061a' ||
		character >= '\u064b' && character <= '\u0652' ||
		character == '\u0670' ||
		character >= '\u06d6' && character <= '\u06dc' ||
		character >= '\u06df' && character <= '\u06e4' ||
		character >= '\u06e7' && character <= '\u06e8' ||
		character >= '\u06ea' && character <= '\u06ed'
}

func openDatabase(ctx context.Context, path string) (*sql.DB, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("database path: %w", err)
	}
	location := url.URL{Scheme: "file", Path: absolute}
	options := url.Values{}
	for _, pragma := range []string{
		"foreign_keys(1)", "busy_timeout(1000)",
		"synchronous(FULL)", "trusted_schema(0)",
	} {
		options.Add("_pragma", pragma)
	}
	location.RawQuery = options.Encode()
	db, err := sql.Open("sqlite", location.String())
	if err != nil {
		return nil, fmt.Errorf("open SQLite: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("connect SQLite: %w", errors.Join(err, db.Close()))
	}
	return db, nil
}

// phrase compiles a bounded literal phrase, not the production search grammar.
// Quotes and FTS operators in input never become query syntax.
func phrase(input string) (string, error) {
	if !utf8.ValidString(input) || utf8.RuneCountInString(input) > 256 {
		return "", fmt.Errorf("query must contain valid UTF-8 and at most 256 runes")
	}
	hasTerm := false
	for _, character := range input {
		if unicode.IsControl(character) {
			return "", fmt.Errorf("query contains a control character")
		}
		hasTerm = hasTerm || unicode.IsLetter(character) || unicode.IsNumber(character)
	}
	if !hasTerm {
		return "", fmt.Errorf("query contains no letters or numbers")
	}
	return `"` + strings.ReplaceAll(strings.TrimSpace(input), `"`, `""`) + `"`, nil
}
