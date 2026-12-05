// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/source_proposal.go

package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/ingest/books"
	"github.com/lex0de/shiapedia/internal/quran"
	"github.com/lex0de/shiapedia/internal/rights"
)

const proposalBookLimit = 64 << 20

func proposeSource(t terminal, cfg config.Config, r *catalog.Registry, output string) error {
	fmt.Fprintln(t.out, "Register an edition in a new manifest proposal. Publisher permission for this specific text is required before granting a capability. A software licence or free download is insufficient.")
	s, provided, err := sourceIdentity(t)
	s.Tradition = "imami"
	if err != nil {
		return err
	}
	for _, previous := range r.Sources {
		if s.ID == previous.ID {
			return fmt.Errorf("source ID already exists; choose a distinct edition identity")
		}
	}
	if err := sourcePermissionBasis(t, &s); err != nil {
		return err
	}
	if provided != "" {
		if !s.Rights.Permissions.Allows("fetch", "store", "display") {
			return fmt.Errorf("%w: a structured book proposal requires confirmed acquisition, storage and display for its primary reading units; leave the file blank to register evidence only", ingest.ErrPermission)
		}
		if err := t.confirm("Inspect the authorized original and compute its pins?", "inspect"); err != nil {
			return err
		}
		op, cancel := context.WithTimeout(t.ctx, cfg.Timeout)
		var err error
		if s.Quran != nil {
			err = inspectProposalQuran(op, &s, provided)
		} else {
			err = inspectProposalBook(op, &s, provided)
		}
		cancel()
		if err != nil {
			return err
		}
	} else {
		s.Book = nil
		s.Quran = nil
		s.Blockers = append(s.Blockers, "No qualified machine-readable artifact or structural inventory")
	}
	if output == "" {
		output, err = t.ask("New manifest proposal path: ")
		if err != nil {
			return err
		}
	}
	if output == "" {
		return fmt.Errorf("choose a new private manifest path")
	}
	body, err := r.Propose(s, time.Now())
	if err != nil {
		return err
	}
	fmt.Fprintf(t.out, "Proposed registry revision %d · %s · %s · %s\n", r.Revision+1, s.ID, terminalText(s.Title), strings.Join(s.Languages, ", "))
	printRights(t.out, s)
	if s.Book != nil {
		fmt.Fprintf(t.out, "%d bytes · %d reading units · %d sections · SHA-256 %s\n", s.Book.Bytes, s.Book.ExpectedRecords, s.Book.ExpectedChapters, s.Book.SHA256)
	}
	if err := t.confirm("Write the validated proposal to "+terminalText(output)+"?", "write"); err != nil {
		return err
	}
	f, err := os.OpenFile(output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("create new proposal: %w", err)
	}
	_, written := f.Write(body)
	if err := errors.Join(written, f.Sync(), f.Close()); err != nil {
		cleanup := os.Remove(output)
		return errors.Join(err, cleanup)
	}
	fmt.Fprintln(t.out, "Proposal saved. Inspect with sources inventory --manifest, then explicitly migrate a stopped library with that manifest.")
	return nil
}

func sourceIdentity(t terminal) (catalog.Source, string, error) {
	s := catalog.Source{Tradition: "imami"}
	var work, arabic, author, authorID, translator, editor, publisher, edition, statement, language, version, format, corpusURI, file string
	fields := []struct {
		prompt string
		dest   *string
	}{
		{"New source ID", &s.ID}, {"Corpus (book or another discovery category)", &s.Kind}, {"Work ID", &work},
		{"Work title", &s.Title}, {"Arabic title (optional)", &arabic}, {"Original author or institution", &author},
		{"Scholar catalogue ID (optional)", &authorID}, {"Translator (optional for a candidate)", &translator}, {"Editor (optional)", &editor},
		{"Original publisher (optional)", &publisher}, {"Source provider", &s.Provider}, {"Official source HTTPS URL", &s.URL},
		{"Edition ID", &edition}, {"Edition and coverage description", &statement}, {"Language code (ar, en, fa, ar-Latn or exact candidate language)", &language},
		{"Pinned edition version", &version}, {"Format (book-jsonl, openiti-markdown, or exact candidate format)", &format},
		{"Exact OpenITI URI (only for OpenITI)", &corpusURI}, {"Authorized local structured book file (blank for metadata only)", &file},
	}
	if err := sourceFields(t, fields); err != nil {
		return s, "", err
	}
	if !catalog.ValidID(s.ID) || !catalog.ValidID(edition) || !catalog.ValidID(s.Kind) || !catalog.ValidID(language) || s.Title == "" || author == "" || version == "" || format == "" || statement == "" || !catalog.SafeURL(s.URL) {
		return s, "", fmt.Errorf("exact source, edition, author, version, format, language, coverage and official URL are required")
	}
	s.Authors, s.Translators = []string{author}, []string{}
	if translator != "" {
		s.Translators = append(s.Translators, translator)
	}
	s.Publisher, s.Languages, s.Formats = sourceOptional(publisher), []string{language}, []string{format}
	s.Status = "unknown"
	s.Upstream.Version, s.Upstream.Kind = &version, "edition"
	s.Editions = []catalog.Edition{{ID: edition, Title: s.Title, Language: language, Statement: &statement, Authors: s.Authors, Translators: s.Translators, Publisher: s.Publisher, Review: "editorial review outstanding"}}
	if editor != "" {
		s.Editions[0].Contributors = append(s.Editions[0].Contributors, struct {
			Name string `json:"name"`
			Role string `json:"role"`
		}{editor, "editor"})
	}
	s.Coverage.Target = &statement
	s.Blockers = []string{"Exact publication authorization outstanding"}
	s.Verification.Date = time.Now().UTC().Format("2006-01-02")
	s.Acquisition.Method = "metadata-only"
	if s.Kind == "book" {
		s.BookWork = work
	}
	if file != "" {
		switch format {
		case "shiapedia-quran-jsonl-v1":
			if s.Kind != "quran-translation" || (language != "en" && language != "fa") || translator == "" {
				return s, "", fmt.Errorf("a local Quran translation needs an exact English or Persian edition and named translator")
			}
			s.Quran = &catalog.QuranSource{EditionID: edition, Role: "translation", Format: format, Version: version, MaxBytes: 16 << 20, URL: s.URL, Conventions: statement}
			return s, file, nil
		case "book-jsonl":
			format = "salafipedia-book-jsonl-v1"
		case "openiti-markdown":
			if corpusURI == "" || language != "ar" {
				return s, "", fmt.Errorf("OpenITI requires an exact Arabic corpus URI")
			}
		default:
			return s, "", fmt.Errorf("registration can inspect only an existing book JSONL or OpenITI export; leave the file blank for this format")
		}
		if s.Kind != "book" || !catalog.ValidID(work) || language != "ar" && language != "en" && language != "fa" || language == "en" && translator == "" {
			return s, "", fmt.Errorf("structured books need an exact work ID, supported language and translation credit where applicable")
		}
		s.Book = &catalog.LocalSource{CollectionID: work, EditionID: edition, Language: language, Version: version, Format: format, ArabicTitle: arabic, AuthorID: authorID, Editor: editor, CorpusURI: corpusURI, MaxBytes: proposalBookLimit}
	}
	return s, file, nil
}

func sourcePermissionBasis(t terminal, s *catalog.Source) error {
	var license, terms, evidence, notice, conditions string
	basis := &catalog.PermissionBasis{Recorded: s.Verification.Date}
	fields := []struct {
		prompt string
		dest   *string
	}{
		{"Rights holder (blank if unresolved)", &basis.Holder}, {"Licence name (optional)", &license}, {"Public licence HTTPS URL (optional)", &terms},
		{"Rights evidence HTTPS URL (optional)", &evidence}, {"Holder evidence reference (URL or owner archive reference, no private correspondence or credentials)", &basis.Reference},
		{"Your interpretation of the evidence for this exact edition", &basis.Scope}, {"Required attribution", &notice},
		{"Exact relevant licence conditions and dates", &conditions}, {"Update obligations", &basis.Updates}, {"Withdrawal obligations", &basis.Withdrawals},
	}
	if err := sourceFields(t, fields); err != nil {
		return err
	}
	s.Rights.Evidence, s.Rights.Conditions = []string{}, []string{}
	s.Rights.License, s.Rights.Terms, s.Rights.Attribution = sourceOptional(license), sourceOptional(terms), sourceOptional(notice)
	for _, v := range []string{terms, evidence} {
		if v != "" {
			if !catalog.SafeURL(v) {
				return fmt.Errorf("public evidence and licence URLs must use HTTPS")
			}
			s.Rights.Evidence = append(s.Rights.Evidence, v)
		}
	}
	if conditions != "" {
		s.Rights.Conditions = append(s.Rights.Conditions, conditions)
	}
	s.Rights.Permissions = make(rights.Permissions, len(rights.Capabilities))
	allowed := false
	for _, cap := range rights.Capabilities {
		v, err := t.ask("Verified " + cap + " decision [allow/deny/unknown, default unknown]: ")
		if err != nil {
			return err
		}
		if v == "" {
			v = "unknown"
		}
		s.Rights.Permissions[cap] = v
		allowed = allowed || v == "allow"
	}
	if err := s.Rights.Permissions.Validate(); err != nil {
		return err
	}
	if allowed {
		if basis.Holder == "" || basis.Reference == "" || basis.Scope == "" || notice == "" || conditions == "" || basis.Updates == "" || basis.Withdrawals == "" {
			return fmt.Errorf("an affirmative decision needs holder evidence, edition scope, attribution, conditions, update and withdrawal requirements")
		}
		if err := t.confirm("Record your verified permission decisions for this edition?", "record"); err != nil {
			return err
		}
		s.Rights.Basis, s.Status = basis, "conditional"
		if len(s.Rights.Evidence) == 0 {
			s.Rights.Evidence = append(s.Rights.Evidence, "Private owner evidence: "+basis.Reference)
		}
	} else if basis.Holder != "" && basis.Reference != "" && basis.Scope != "" && basis.Updates != "" && basis.Withdrawals != "" {
		s.Rights.Basis = basis
	}
	return nil
}

func inspectProposalBook(ctx context.Context, s *catalog.Source, path string) error {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > proposalBookLimit {
		return fmt.Errorf("input must be a nonempty regular book file within 64 MiB")
	}
	hash := sha256.New()
	r := &io.LimitedReader{R: f, N: proposalBookLimit + 1}
	report, err := books.Inventory(ctx, io.TeeReader(r, hash), *s)
	if err != nil {
		return err
	}
	observed := proposalBookLimit + 1 - r.N
	if observed != info.Size() {
		return fmt.Errorf("input size changed during inspection")
	}
	b := s.Book
	b.Bytes, b.SHA256 = observed, hex.EncodeToString(hash.Sum(nil))
	b.InventorySHA256, b.ChapterInventory = report.InventorySHA256, report.SectionSHA256
	b.ExpectedChapters, b.ExpectedRecords, b.Volumes = report.Sections, report.Records, report.Volumes
	b.Qualified, b.Coverage = true, "partial"
	b.InventoryEvidence = "Operator-supplied edition inventory, structurally inspected " + s.Verification.Date + "; " + strconv.Itoa(report.Records) + " reading units"
	b.Conventions = "Preserve the supplied structured edition and its original locators. Independently verified print completeness remains outstanding."
	b.Notice = *s.Rights.Attribution
	parser := s.LocalParser()
	s.Acquisition.Method, s.Acquisition.Parser, s.Acquisition.Hash = "pinned-local-file", &parser, &b.SHA256
	s.Coverage.Expected = &b.ExpectedRecords
	return nil
}

func sourceFields(t terminal, fields []struct {
	prompt string
	dest   *string
}) error {
	for _, f := range fields {
		v, err := t.ask(f.prompt + ": ")
		if err != nil {
			return err
		}
		if len(v) > 2048 || strings.ContainsRune(v, 0) {
			return fmt.Errorf("source registration field exceeds allowed bounds")
		}
		*f.dest = v
	}
	return nil
}

func sourceOptional(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

// inspectProposalQuran uses the same full keyed validation as production ingestion.
func inspectProposalQuran(ctx context.Context, s *catalog.Source, path string) error {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > 16<<20 {
		return fmt.Errorf("translation must be a nonempty regular file within 16 MiB")
	}
	hash := sha256.New()
	q := s.Quran
	q.Bytes = info.Size()
	q.Notice = *s.Rights.Attribution
	var report ingest.Report
	if _, err := ingest.Validate(ctx, io.TeeReader(f, hash), q, &report, func(quran.Verse) error { return nil }); err != nil {
		return err
	}
	q.SHA256 = hex.EncodeToString(hash.Sum(nil))
	q.Qualified = true
	q.AcquiredAt = time.Now().UTC().Format(time.RFC3339)
	q.VerifiedAt = q.AcquiredAt
	q.Validation = "structurally-validated-awaiting-editorial-review"
	parser := "quran-jsonl-v1"
	s.Acquisition.Method = "pinned-local-file"
	s.Acquisition.Parser = &parser
	s.Acquisition.Hash = &q.SHA256
	s.Acquisition.URL = &q.URL
	s.Coverage.Expected = &report.Records
	return nil
}
