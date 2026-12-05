// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/tools/quran-inventory/main.go

// Command quran-inventory measures an already authorized local provider artifact.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/quran"
)

func main() {
	path := flag.String("file", "", "Retained authorized original")
	format := flag.String("format", "tanzil-translation-txt-v1", "Implemented provider format")
	flag.Parse()
	if err := inspect(*path, *format); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func inspect(path, format string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var report ingest.Report
	_, err = ingest.Validate(ctx, f, &catalog.QuranSource{Format: format, Role: "translation", Version: "2022-04-11"}, &report, func(quran.Verse) error { return nil })
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(report)
}
