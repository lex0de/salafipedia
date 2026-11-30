// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/app/cli.go

// Package app composes the CLI, store and read-only web server.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/config"
	"github.com/lex0de/salafipedia/internal/store"
	"github.com/lex0de/salafipedia/internal/web"
)

// Version identifies this milestone; release automation may set it with -ldflags.
var Version = "0.1.0-dev.m1b"

const help = `Salafipedia - a local Islamic reference library

Usage: salafipedia [options] COMMAND [options]
  --help                         Show this help
  --version                      Show application version
  serve                          Start the read-only website
  migrate                        Initialize/update schema and registry explicitly
  sources list                   List public candidate metadata (offline)
  sources verify --source ID      Check candidate metadata and admission state
  verify                         Check schema, hashes, constraints and indexes
  dev fixtures --confirm-synthetic
                                 Publish invented data into an empty library

Options: --data-dir PATH --manifest PATH --listen HOST:PORT --base-url ORIGIN
         --json --timeout DURATION --log-level debug|info|warn|error
         --read-timeout DURATION --write-timeout DURATION
Flags override SALAFIPEDIA_ environment values and defaults.
Development fixtures require an explicit --data-dir; never loaded by serve.
`

type options struct {
	command                string
	flags                  map[string]string
	source                 string
	confirm, help, version bool
}

func parse(args []string) (options, error) {
	var o options
	o.flags = map[string]string{}
	fs := flag.NewFlagSet("salafipedia", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	for _, name := range []string{"data-dir", "manifest", "listen", "base-url", "timeout", "log-level", "read-timeout", "write-timeout"} {
		fs.String(name, "", "")
	}
	fs.Bool("json", false, "")
	fs.StringVar(&o.source, "source", "", "")
	fs.BoolVar(&o.confirm, "confirm-synthetic", false, "")
	fs.BoolVar(&o.help, "help", false, "")
	fs.BoolVar(&o.version, "version", false, "")
	var flags, words []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") {
			words = append(words, arg)
			continue
		}
		flags = append(flags, arg)
		name := strings.TrimLeft(strings.SplitN(arg, "=", 2)[0], "-")
		if !strings.Contains(arg, "=") && name != "json" && name != "help" && name != "version" && name != "confirm-synthetic" {
			if i+1 >= len(args) {
				return o, fmt.Errorf("missing value for %s", arg)
			}
			i++
			flags = append(flags, args[i])
		}
	}
	if err := fs.Parse(flags); err != nil {
		return o, err
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "source", "confirm-synthetic", "help", "version":
		default:
			o.flags[f.Name] = f.Value.String()
		}
	})
	o.command = strings.Join(words, " ")
	if o.help || o.version {
		return o, nil
	}
	switch o.command {
	case "serve", "migrate", "sources list", "sources verify", "verify", "dev fixtures":
	default:
		return o, fmt.Errorf("choose an implemented command; see --help")
	}
	if o.source != "" && o.command != "sources verify" {
		return o, fmt.Errorf("--source requires sources verify")
	}
	if o.command == "sources verify" && o.source == "" {
		return o, fmt.Errorf("--source is required")
	}
	if o.confirm && o.command != "dev fixtures" {
		return o, fmt.Errorf("--confirm-synthetic requires dev fixtures")
	}
	if o.command == "dev fixtures" && (o.flags["data-dir"] == "" || !o.confirm) {
		return o, fmt.Errorf("fixtures require explicit --data-dir and --confirm-synthetic")
	}
	return o, nil
}

// Run is testable without process exits or global flag/environment mutation.
func Run(ctx context.Context, args []string, out, errOut io.Writer, lookup func(string) (string, bool)) int {
	o, err := parse(args)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	if o.help {
		fmt.Fprint(out, help)
		return 0
	}
	if o.version {
		fmt.Fprintln(out, "salafipedia "+Version)
		return 0
	}
	cfg, err := config.Load(o.flags, lookup)
	if err != nil {
		return failure(errOut, o.flags["json"] == "true", 2, "configuration", err)
	}
	registry, err := catalog.Load(cfg.Manifest)
	if err != nil {
		return failure(errOut, cfg.JSON, 4, "manifest_invalid", err)
	}
	if o.command == "sources list" {
		public := make([]catalog.PublicSource, 0, len(registry.Sources))
		for _, s := range registry.Sources {
			public = append(public, s.Public())
		}
		if cfg.JSON {
			return output(out, public)
		}
		for _, s := range public {
			if _, err := fmt.Fprintf(out, "%s\t%s\t%s\n", s.ID, s.Status, s.Availability); err != nil {
				return 1
			}
		}
		return 0
	}
	if o.command == "sources verify" {
		for _, s := range registry.Sources {
			if s.ID == o.source {
				report := struct {
					Source                      catalog.PublicSource
					MetadataValid, BodyAdmitted bool
				}{s.Public(), true, false}
				if cfg.JSON {
					if code := output(out, report); code != 0 {
						return code
					}
				} else {
					fmt.Fprintf(out, "%s: metadata valid; body admission blocked (%s). No network acquisition performed.\n", s.ID, s.Status)
				}
				return 3
			}
		}
		return failure(errOut, cfg.JSON, 2, "unknown_source", fmt.Errorf("unknown source ID"))
	}
	opCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	s, err := store.Open(opCtx, cfg.DataDir, o.command != "serve", o.command == "migrate")
	cancel()
	if err != nil {
		return operationFailure(errOut, cfg.JSON, err)
	}
	code := 0
	if o.command == "serve" {
		logger := slog.New(slog.NewTextHandler(errOut, &slog.HandlerOptions{Level: cfg.LogLevel}))
		err = web.Serve(ctx, cfg, s, registry, logger)
	} else {
		workCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
		switch o.command {
		case "migrate":
			err = s.Migrate(workCtx, registry, Version)
		case "verify":
			err = s.CheckRegistry(workCtx, registry)
			if err == nil {
				err = s.Verify(workCtx)
			}
		case "dev fixtures":
			err = s.CheckRegistry(workCtx, registry)
			if err == nil {
				err = s.SeedDevelopment(workCtx)
			}
		}
		cancel()
		if err == nil {
			if cfg.JSON {
				code = output(out, struct{ Command, Status string }{o.command, "ok"})
			} else {
				_, err = fmt.Fprintln(out, o.command+": ok")
			}
		}
	}
	err = errors.Join(err, s.Close())
	if err != nil {
		return operationFailure(errOut, cfg.JSON, err)
	}
	return code
}

func output(out io.Writer, value any) int {
	if json.NewEncoder(out).Encode(value) != nil {
		return 1
	}
	return 0
}
func failure(out io.Writer, jsonOutput bool, exit int, code string, err error) int {
	if jsonOutput {
		output(out, struct {
			Error string `json:"error"`
			Code  string `json:"code"`
			Exit  int    `json:"exit"`
		}{err.Error(), code, exit})
	} else {
		fmt.Fprintf(out, "%s: %v\n", code, err)
	}
	return exit
}
func operationFailure(out io.Writer, jsonOutput bool, err error) int {
	if errors.Is(err, context.Canceled) {
		return failure(out, jsonOutput, 130, "interrupted", err)
	}
	if errors.Is(err, store.ErrIntegrity) {
		return failure(out, jsonOutput, 4, "integrity", err)
	}
	return failure(out, jsonOutput, 1, "operation_failed", err)
}

// Main uses only the environment supplied by the invoking operator.
func Main(ctx context.Context, args []string) int {
	return Run(ctx, args, os.Stdout, os.Stderr, os.LookupEnv)
}
