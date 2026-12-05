// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/quran/parse.go

// Package quran parses provider formats without rewriting original text fields.
package quran

import (
	"bufio"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	model "github.com/lex0de/shiapedia/internal/quran"
)

// ParserVersion changes when extraction or validation semantics change.
const ParserVersion = "quran-v3"

// Parse streams keyed records and returns exact source front matter.
func Parse(ctx context.Context, r io.Reader, format string, emit func(model.Verse) error) (string, error) {
	r = &boundedReader{ctx: ctx, r: r, left: 16 << 20}
	switch format {
	case "shiapedia-quran-jsonl-v1":
		return localJSONL(ctx, r, emit)
	case "tanzil-translation-txt-v1":
		return transliteration(ctx, r, emit)
	case "tanzil-xml":
		return tanzil(ctx, r, emit)
	case "quranenc-csv":
		return quranenc(ctx, r, emit)
	case "tanzil-transliteration-txt":
		return transliteration(ctx, r, emit)
	default:
		return "", fmt.Errorf("unsupported reviewed Quran format")
	}
}

type boundedReader struct {
	ctx  context.Context
	r    io.Reader
	left int64
}

func (r *boundedReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	if r.left <= 0 {
		return 0, fmt.Errorf("parser input exceeds 16 MiB")
	}
	if int64(len(p)) > r.left {
		p = p[:r.left]
	}
	n, err := r.r.Read(p)
	r.left -= int64(n)
	return n, err
}

func tanzil(ctx context.Context, r io.Reader, emit func(model.Verse) error) (string, error) {
	d := xml.NewDecoder(r)
	var notice strings.Builder
	surah, depth, root := 0, 0, false
	for {
		if err := ctx.Err(); err != nil {
			return notice.String(), err
		}
		token, err := d.Token()
		if err == io.EOF {
			if depth != 0 || !root {
				return notice.String(), fmt.Errorf("incomplete XML")
			}
			return notice.String(), nil
		}
		if err != nil {
			return notice.String(), err
		}
		switch t := token.(type) {
		case xml.Directive:
			return notice.String(), fmt.Errorf("XML directives and external entities are prohibited")
		case xml.ProcInst:
			if t.Target != "xml" || root {
				return notice.String(), fmt.Errorf("unexpected XML instruction")
			}
		case xml.Comment:
			if notice.Len()+len(t) > 32768 {
				return "", fmt.Errorf("oversized source notice")
			}
			notice.Write(t)
		case xml.StartElement:
			depth++
			if depth > 3 || t.Name.Space != "" {
				return "", fmt.Errorf("unexpected XML structure")
			}
			attrs := map[string]string{}
			for _, a := range t.Attr {
				if a.Name.Space != "" {
					return "", fmt.Errorf("XML attribute namespace is prohibited")
				}
				if _, exists := attrs[a.Name.Local]; exists {
					return "", fmt.Errorf("duplicate XML attribute")
				}
				attrs[a.Name.Local] = a.Value
			}
			switch {
			case depth == 1 && t.Name.Local == "quran" && !root:
				if len(attrs) > 0 {
					return "", fmt.Errorf("unexpected root attributes")
				}
				root = true
			case depth == 2 && t.Name.Local == "sura":
				for key := range attrs {
					if key != "index" && key != "name" {
						return "", fmt.Errorf("unexpected surah attribute")
					}
				}
				next, e := strconv.Atoi(attrs["index"])
				if e != nil || next != surah+1 || next > 114 {
					return "", fmt.Errorf("invalid surah key")
				}
				surah = next
			case depth == 3 && t.Name.Local == "aya":
				ayah, e := strconv.Atoi(attrs["index"])
				if e != nil {
					return "", fmt.Errorf("invalid ayah key")
				}
				for key := range attrs {
					if key != "index" && key != "text" && key != "bismillah" {
						return "", fmt.Errorf("unrecognized ayah field")
					}
				}
				if err := emit(model.Verse{Surah: surah, Ayah: ayah, Text: attrs["text"], Header: attrs["bismillah"], UpstreamID: fmt.Sprintf("%d:%d", surah, ayah)}); err != nil {
					return notice.String(), err
				}
			default:
				return "", fmt.Errorf("unexpected XML element")
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return "", fmt.Errorf("unexpected XML text")
			}
		}
	}
}

func quranenc(ctx context.Context, r io.Reader, emit func(model.Verse) error) (string, error) {
	reader := bufio.NewReader(r)
	front, err := csvRecord(reader)
	if err != nil {
		return "", err
	}
	if len(front) != 5 || !strings.HasPrefix(front[0], "Translation Info:") {
		return "", fmt.Errorf("missing QuranEnc transcript information")
	}
	for _, extra := range front[1:] {
		if extra != "" {
			return front[0], fmt.Errorf("unexpected transcript information fields")
		}
	}
	header, err := csvRecord(reader)
	if err != nil {
		return front[0], err
	}
	if len(header) != 5 || strings.Join(header, ",") != "id,sura,aya,translation,footnotes" {
		return front[0], fmt.Errorf("unexpected QuranEnc CSV schema")
	}
	id := 0
	for {
		if err := ctx.Err(); err != nil {
			return front[0], err
		}
		fields, err := csvRecord(reader)
		if err == io.EOF {
			return front[0], nil
		}
		if err != nil {
			return front[0], err
		}
		if len(fields) != 5 {
			return front[0], fmt.Errorf("CSV field count mismatch")
		}
		for _, field := range fields {
			if !utf8.ValidString(field) {
				return front[0], fmt.Errorf("invalid UTF-8 CSV field")
			}
		}
		n, e1 := strconv.Atoi(fields[0])
		s, e2 := strconv.Atoi(fields[1])
		a, e3 := strconv.Atoi(fields[2])
		id++
		if e1 != nil || e2 != nil || e3 != nil || n != id {
			return front[0], fmt.Errorf("invalid QuranEnc source numbering at record %d", id)
		}
		verse := model.Verse{Surah: s, Ayah: a, Text: fields[3], UpstreamID: fields[0]}
		if fields[4] != "" {
			verse.Notes = []string{fields[4]}
		}
		if err := emit(verse); err != nil {
			return front[0], err
		}
	}
}

// csvRecord preserves CR/LF inside quoted fields. encoding/csv deliberately
// normalizes embedded CRLF, which would violate exact note preservation.
func csvRecord(r *bufio.Reader) ([]string, error) {
	var fields []string
	var field strings.Builder
	quoted, closed, started := false, false, false
	size := 0
	for {
		c, err := r.ReadByte()
		if err == io.EOF {
			if quoted {
				return nil, fmt.Errorf("unterminated CSV quote")
			}
			if !started && len(fields) == 0 && field.Len() == 0 {
				return nil, io.EOF
			}
			return append(fields, field.String()), nil
		}
		if err != nil {
			return nil, err
		}
		size++
		if size > 1<<20 {
			return nil, fmt.Errorf("CSV record exceeds one MiB")
		}
		if quoted {
			if c == '"' {
				next, e := r.Peek(1)
				if e == nil && next[0] == '"' {
					if _, e := r.ReadByte(); e != nil {
						return nil, e
					}
					field.WriteByte('"')
				} else {
					quoted = false
					closed = true
				}
			} else {
				field.WriteByte(c)
			}
			continue
		}
		if c == ',' {
			fields = append(fields, field.String())
			if len(fields) > 16 {
				return nil, fmt.Errorf("excessive CSV fields")
			}
			field.Reset()
			closed = false
			started = false
			continue
		}
		if c == '\n' || c == '\r' {
			if c == '\r' {
				next, e := r.Peek(1)
				if e == nil && next[0] == '\n' {
					if _, e := r.ReadByte(); e != nil {
						return nil, e
					}
				}
			}
			return append(fields, field.String()), nil
		}
		if closed {
			return nil, fmt.Errorf("data after closing CSV quote")
		}
		if c == '"' {
			if started {
				return nil, fmt.Errorf("quote inside unquoted CSV field")
			}
			quoted = true
			started = true
			continue
		}
		started = true
		field.WriteByte(c)
	}
}

func transliteration(ctx context.Context, r io.Reader, emit func(model.Verse) error) (string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var notice strings.Builder
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		line := scanner.Text()
		if strings.HasPrefix(line, "#") {
			if notice.Len()+len(line) > 32768 {
				return "", fmt.Errorf("notice too large")
			}
			notice.WriteString(line + "\n")
			continue
		}
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		if len(parts) != 3 {
			return "", fmt.Errorf("transliteration requires explicit surah|ayah|text keys")
		}
		s, e1 := strconv.Atoi(parts[0])
		a, e2 := strconv.Atoi(parts[1])
		if e1 != nil || e2 != nil {
			return "", fmt.Errorf("invalid transliteration key")
		}
		if err := emit(model.Verse{Surah: s, Ayah: a, Text: parts[2], UpstreamID: parts[0] + ":" + parts[1]}); err != nil {
			return "", err
		}
	}
	return notice.String(), scanner.Err()
}
