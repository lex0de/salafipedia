// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/cmd/salafipedia/main.go

package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/lex0de/salafipedia/internal/app"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := app.Main(ctx, os.Args[1:])
	cancel()
	os.Exit(code)
}
