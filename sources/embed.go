// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/sources/embed.go

// Package sources embeds the reviewed candidate registry for offline use.
package sources

import _ "embed"

//go:embed manifest.json
var manifest []byte

// Manifest returns an independent copy of the shipped registry.
func Manifest() []byte { return append([]byte(nil), manifest...) }
