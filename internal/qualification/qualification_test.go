// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/qualification/qualification_test.go

package qualification

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

//go:embed testdata/synthetic.json
var fixtureJSON []byte

type fixtureRecord struct {
	ID       int      `json:"id"`
	Original string   `json:"original"`
	Aliases  []string `json:"aliases"`
}

func newLibrary(t *testing.T) (*sql.DB, string, []fixtureRecord) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "library with spaces.sqlite")
	db := mustOpen(t, path)
	var mode string
	if err := db.QueryRowContext(t.Context(), "PRAGMA journal_mode=WAL").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("enable WAL: mode=%q error=%v", mode, err)
	}
	if _, err := db.ExecContext(t.Context(), schema); err != nil {
		t.Fatalf("create synthetic schema and FTS5: %v", err)
	}
	var fixture struct {
		FixtureOnly bool            `json:"fixture_only"`
		Records     []fixtureRecord `json:"records"`
	}
	if err := json.Unmarshal(fixtureJSON, &fixture); err != nil || !fixture.FixtureOnly {
		t.Fatalf("invalid synthetic fixture: %v", err)
	}
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback(t, tx)
	for _, record := range fixture.Records {
		if err := insertDocument(t.Context(), tx, record); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return db, path, fixture.Records
}

func mustOpen(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := openDatabase(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	return db
}

func rollback(t *testing.T, tx *sql.Tx) {
	t.Helper()
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		t.Errorf("rollback: %v", err)
	}
}

func insertDocument(ctx context.Context, tx *sql.Tx, record fixtureRecord) error {
	if !utf8.ValidString(record.Original) {
		return fmt.Errorf("invalid original UTF-8")
	}
	projection := normalize(record.Original)
	aliases := normalize(strings.Join(record.Aliases, " "))
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO documents(id,parent_id,original,normalized,aliases) VALUES (?,1,?,?,?)",
		record.ID, record.Original, projection, aliases); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO original_fts(rowid,original) VALUES (?,?)", record.ID, record.Original); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx,
		"INSERT INTO normalized_fts(rowid,normalized,aliases) VALUES (?,?,?)", record.ID, projection, aliases)
	return err
}

func search(t *testing.T, db *sql.DB, input string, exact bool) []int {
	t.Helper()
	queryInput := input
	if !exact {
		queryInput = normalize(input)
	}
	compiled, err := phrase(queryInput)
	if err != nil {
		t.Fatal(err)
	}
	statement := `SELECT d.id FROM normalized_fts JOIN documents d
		ON d.id=normalized_fts.rowid WHERE normalized_fts MATCH ? ORDER BY d.id`
	arguments := []any{compiled}
	if exact {
		statement = `SELECT d.id FROM original_fts JOIN documents d
			ON d.id=original_fts.rowid WHERE original_fts MATCH ? AND instr(d.original,?)>0 ORDER BY d.id`
		arguments = append(arguments, input)
	}
	rows, err := db.QueryContext(t.Context(), statement, arguments...)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close search rows: %v", err)
		}
	}()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return ids
}

func checkIntegrity(t *testing.T, db *sql.DB) {
	t.Helper()
	var result string
	if err := db.QueryRowContext(t.Context(), "PRAGMA integrity_check").Scan(&result); err != nil || result != "ok" {
		t.Fatalf("integrity: %q, %v", result, err)
	}
	rows, err := db.QueryContext(t.Context(), "PRAGMA foreign_key_check")
	if err != nil {
		t.Fatal(err)
	}
	if rows.Next() {
		t.Error("foreign_key_check returned a violation")
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		"INSERT INTO original_fts(original_fts,rank) VALUES ('integrity-check',1)",
		"INSERT INTO normalized_fts(normalized_fts,rank) VALUES ('integrity-check',1)",
	} {
		if _, err := db.ExecContext(t.Context(), statement); err != nil {
			t.Fatalf("FTS external-content consistency: %v", err)
		}
	}
}

func TestDatabaseAndUTF8(t *testing.T) {
	db, path, records := newLibrary(t)
	var version, mode string
	if err := db.QueryRowContext(t.Context(), "SELECT sqlite_version()").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(t.Context(), "PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("WAL: %s, %v", mode, err)
	}
	t.Logf("SQLite %s; WAL=%s; synthetic records=%d", version, mode, len(records))
	for _, record := range records {
		var original, projection string
		if err := db.QueryRowContext(t.Context(), "SELECT original,normalized FROM documents WHERE id=?", record.ID).
			Scan(&original, &projection); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal([]byte(original), []byte(record.Original)) || sha256.Sum256([]byte(original)) != sha256.Sum256([]byte(record.Original)) {
			t.Errorf("record %d original bytes changed", record.ID)
		}
		if !utf8.ValidString(original) || !utf8.ValidString(projection) {
			t.Errorf("record %d contains invalid UTF-8", record.ID)
		}
	}
	checkIntegrity(t, db)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := mustOpen(t, path)
	if got := search(t, reopened, "البِدْعَة", true); !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("reopened original index: %v", got)
	}
	checkIntegrity(t, reopened)
}

func TestSearch(t *testing.T) {
	db, _, _ := newLibrary(t)
	tests := []struct {
		name  string
		query string
		exact bool
		want  []int
	}{
		{"Arabic exact marks", "البِدْعَة", true, []int{1}},
		{"Arabic exact absent marks", "البدعة", true, nil},
		{"Arabic normalized marks", "البدعة", false, []int{1}},
		{"Arabic phrase", "البحث العربي المتعدد الكلمات", false, []int{2}},
		{"Arabic phrase order", "العربي البحث", false, nil},
		{"English phrase", "wiping over socks", true, []int{3}},
		{"English case fold", "WIPING OVER SOCKS", false, []int{3}},
		{"English phrase order", "socks over wiping", false, nil},
		{"Tatweel", "تطويل", false, []int{9}},
		{"Tatweel exact", "تطويل", true, nil},
		{"Annotation", "ورمز تجريبي", false, []int{9}},
		{"Hamza retained", "ألم", false, []int{10}},
		{"Plain alif distinct", "الم", false, []int{12}},
		{"Maddah retained", "اثار", false, nil},
		{"Maddah query", "آثار", false, []int{10}},
		{"Below hamza retained", "ايمان", false, nil},
		{"Wasla retained", "اسم", false, nil},
		{"Ayn distinct", "علم", false, []int{11}},
		{"Ta marbuta retained", "رحمة", false, []int{11}},
		{"Ha distinct", "رحمه", false, []int{12}},
		{"Alif maqsura retained", "على", false, []int{11}},
		{"Ya distinct", "علي", false, []int{12}},
		{"Western digits", "2:255", false, []int{13}},
		{"Arabic digits", "٢:٢٥٥", false, []int{13}},
		{"Persian digits", "۲:۲۵۵", false, []int{13}},
		{"Western digits exact", "2:255", true, nil},
		{"Latin precomposed accent", "café", true, []int{15}},
		{"Latin decomposed accent", "cafe\u0301", true, []int{15}},
		{"Latin folded accent", "cafe", false, []int{15}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := search(t, db, test.query, test.exact); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("query %q exact=%v: got %v, want %v", test.query, test.exact, got, test.want)
			}
		})
	}
}

func TestCuratedAliasExperiment(t *testing.T) {
	db, _, _ := newLibrary(t)
	groups := []struct {
		queries []string
		want    []int
	}{
		{[]string{"Tawhid", "Tawheed", "Tawḥīd", "توحيد"}, []int{4}},
		{[]string{"Aqidah", "Aqeedah", "ʿAqīdah", "عقيدة"}, []int{5}},
		{[]string{"Manhaj", "منهج"}, []int{6}},
		{[]string{"Bidah", "Bidʿah", "بدعة"}, []int{1}},
		{[]string{"Bid'ah", "Bid’ah", "Bidʼah", "Bid‘ah"}, []int{1, 14}},
		{[]string{"Ibn Taymiyyah", "Ibn Taymiyya", "ابن تيمية"}, []int{7}},
		{[]string{"Ibn al-Qayyim", "Ibn Qayyim al-Jawziyyah", "ابن قيم الجوزية"}, []int{8}},
	}
	for _, group := range groups {
		for _, query := range group.queries {
			t.Run(query, func(t *testing.T) {
				if got := search(t, db, query, false); !reflect.DeepEqual(got, group.want) {
					t.Fatalf("got %v, want %v", got, group.want)
				}
			})
		}
	}
}

func TestLiteralExactPostfilter(t *testing.T) {
	db, _, _ := newLibrary(t)
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback(t, tx)
	for _, record := range []fixtureRecord{
		{ID: 101, Original: "alpha, beta"},
		{ID: 102, Original: "alpha beta"},
		{ID: 103, Original: "Alpha beta"},
	} {
		if err := insertDocument(t.Context(), tx, record); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if got := search(t, db, "alpha beta", false); !reflect.DeepEqual(got, []int{101, 102, 103}) {
		t.Fatalf("token phrase candidates: %v", got)
	}
	if got := search(t, db, "alpha beta", true); !reflect.DeepEqual(got, []int{102}) {
		t.Fatalf("literal punctuation/case postfilter: %v", got)
	}
}

func TestForeignKeysEveryConnection(t *testing.T) {
	db, _, _ := newLibrary(t)
	for round := range 2 {
		var connections []*sql.Conn
		for index := range 4 {
			connection, err := db.Conn(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			connections = append(connections, connection)
			t.Cleanup(func() {
				if err := connection.Close(); err != nil && !errors.Is(err, sql.ErrConnDone) {
					t.Error(err)
				}
			})
			var enabled, trusted, synchronous int
			for pragma, value := range map[string]*int{
				"PRAGMA foreign_keys": &enabled, "PRAGMA trusted_schema": &trusted, "PRAGMA synchronous": &synchronous,
			} {
				if err := connection.QueryRowContext(t.Context(), pragma).Scan(value); err != nil {
					t.Fatal(err)
				}
			}
			if enabled != 1 || trusted != 0 || synchronous != 2 {
				t.Fatalf("connection %d/%d PRAGMA state: foreign_keys=%d trusted=%d synchronous=%d", round, index, enabled, trusted, synchronous)
			}
			if _, err := connection.ExecContext(t.Context(),
				"INSERT INTO documents(id,parent_id,original,normalized,aliases) VALUES (?,999,'orphan','orphan','')", 200+index); err == nil {
				t.Fatalf("connection %d/%d accepted orphan", round, index)
			}
		}
		for _, connection := range connections {
			if err := connection.Close(); err != nil {
				t.Fatal(err)
			}
		}
		db.SetMaxIdleConns(0)
		db.SetMaxIdleConns(4)
	}
	checkIntegrity(t, db)
}

func TestTransactionsAndRollback(t *testing.T) {
	db, _, _ := newLibrary(t)
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback(t, tx)
	if err := insertDocument(t.Context(), tx, fixtureRecord{ID: 100, Original: "rollbacktoken"}); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), "INSERT INTO parents(id) VALUES (1)"); err == nil {
		t.Fatal("expected duplicate-key failure")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if got := search(t, db, "rollbacktoken", false); len(got) != 0 {
		t.Fatalf("rolled-back FTS rows leaked: %v", got)
	}
	var count int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM documents WHERE id=100").Scan(&count); err != nil || count != 0 {
		t.Fatalf("rolled-back document: count=%d error=%v", count, err)
	}
	checkIntegrity(t, db)
}

func TestConcurrentReadersAndWriter(t *testing.T) {
	db, path, records := newLibrary(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	ready := make(chan error, 4)
	results := make(chan error, 4)
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	for range 4 {
		go func() {
			results <- readSnapshot(ctx, db, len(records), ready, release)
		}()
	}
	for range 4 {
		if err := <-ready; err != nil {
			t.Fatal(err)
		}
	}
	writer := mustOpen(t, path)
	tx, err := writer.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback(t, tx)
	if err := insertDocument(ctx, tx, fixtureRecord{ID: 100, Original: "committedtoken"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	unblock()
	for range 4 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if got := search(t, db, "committedtoken", false); !reflect.DeepEqual(got, []int{100}) {
		t.Fatalf("new snapshots miss committed write: %v", got)
	}
	checkIntegrity(t, db)
}

func readSnapshot(ctx context.Context, db *sql.DB, expected int, ready chan<- error, release <-chan struct{}) (result error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		ready <- err
		return err
	}
	defer func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			result = errors.Join(result, err)
		}
	}()
	var before, after int
	err = tx.QueryRowContext(ctx, "SELECT count(*) FROM documents").Scan(&before)
	ready <- err
	if err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-release:
	}
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM documents").Scan(&after); err != nil {
		return err
	}
	if before != expected || after != expected {
		return fmt.Errorf("reader observed partial/new snapshot: %d -> %d, want %d", before, after, expected)
	}
	return tx.Commit()
}

func TestContextCancellation(t *testing.T) {
	db, _, _ := newLibrary(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := db.ExecContext(ctx, "INSERT INTO parents(id) VALUES (2)"); !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-cancelled execution: %v", err)
	}
	ctx, cancel = context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	started := time.Now()
	var result int64
	err := db.QueryRowContext(ctx, `WITH RECURSIVE counter(x) AS
		(VALUES(1) UNION ALL SELECT x+1 FROM counter WHERE x<1000000000)
		SELECT sum(x) FROM counter`).Scan(&result)
	if err == nil || ctx.Err() == nil || time.Since(started) > 2*time.Second {
		t.Fatalf("in-flight cancellation: %v, context=%v, elapsed=%s", err, ctx.Err(), time.Since(started))
	}
	t.Logf("in-flight query stopped after %s: %v", time.Since(started), err)
	checkIntegrity(t, db)
}

func TestMalformedQueriesAndParameters(t *testing.T) {
	db, _, _ := newLibrary(t)
	for _, input := range []string{"", "   ", "***", "\x00", "a\nb", string([]byte{0xff}), strings.Repeat("ع", 257)} {
		if _, err := phrase(input); err == nil {
			t.Errorf("accepted invalid query %q", input)
		}
	}
	for _, input := range []string{`"unclosed`, `a" OR b`, `NEAR(a b)`, `original:secret`, `x'); DROP TABLE parents; --`, `O'Reilly`} {
		if got := search(t, db, input, false); len(got) != 0 {
			t.Errorf("literal hostile query %q unexpectedly matched: %v", input, got)
		}
	}
	checkIntegrity(t, db)
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback(t, tx)
	if err := insertDocument(t.Context(), tx, fixtureRecord{ID: 100, Original: "x'); DROP TABLE documents; --"}); err != nil {
		t.Fatal(err)
	}
	if err := insertDocument(t.Context(), tx, fixtureRecord{ID: 101, Original: string([]byte{0xff})}); err == nil {
		t.Fatal("invalid original UTF-8 accepted")
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	var original string
	if err := db.QueryRowContext(t.Context(), "SELECT original FROM documents WHERE id=?", 100).Scan(&original); err != nil || original != "x'); DROP TABLE documents; --" {
		t.Fatalf("parameter round trip: %q, %v", original, err)
	}
	checkIntegrity(t, db)
}

func TestTokenizerObservations(t *testing.T) {
	db, _, _ := newLibrary(t)
	if _, err := db.ExecContext(t.Context(), `CREATE VIRTUAL TABLE probe USING fts5(text, tokenize='unicode61 remove_diacritics 0')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), "INSERT INTO probe(text) VALUES (?)", "البِدْعَة تـطـويـل أَلَم ٢:٢٥٥ Tawḥīd Bidʼah"); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"البدعة", "البِدْعَة", "تطويل", "ألم", "الم", "2:255", "٢:٢٥٥", "Tawhid", "Tawḥīd", "Bid'ah", "Bidʼah"} {
		compiled, err := phrase(query)
		if err != nil {
			t.Fatal(err)
		}
		var count int
		if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM probe WHERE probe MATCH ?", compiled).Scan(&count); err != nil {
			t.Fatal(err)
		}
		t.Logf("raw unicode61 query=%q matches=%d", query, count)
	}
}
