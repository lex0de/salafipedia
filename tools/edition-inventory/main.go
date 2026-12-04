// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/tools/edition-inventory/main.go

// Command edition-inventory inspects an authorized local OpenITI artifact.
// It calculates proposed pins only; it grants no rights and records no approval.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"syscall"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest/books"
)

func main() {
	path := flag.String("file", "", "Authorized local original")
	spec := flag.String("specification", "", "JSON source proposal with documented acquisition and storage rights")
	flag.Parse()
	if err := inspect(*path, *spec); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func inspect(path, spec string) error {
	f, err := os.Open(spec)
	if err != nil {
		return err
	}
	defer f.Close()
	var s catalog.Source
	dec := json.NewDecoder(io.LimitReader(f, 256<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return err
	}
	if s.Book == nil || !s.Rights.Permissions.Allows("fetch", "store") || len(s.Rights.Evidence) == 0 {
		return fmt.Errorf("documented book acquisition and storage qualification required")
	}
	artifact, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer artifact.Close()
	info, err := artifact.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > 64<<20 {
		return fmt.Errorf("artifact must be a regular file within 64 MiB")
	}
	digest := sha256.New()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	r, err := books.Inventory(ctx, io.TeeReader(artifact, digest), s)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(struct {
		SHA256 string
		Bytes  int64
		Report books.Report
	}{fmt.Sprintf("%x", digest.Sum(nil)), info.Size(), r})
}
