// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/app/dossiers.go

package app

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/config"
	"github.com/lex0de/salafipedia/internal/dossiers"
	"github.com/lex0de/salafipedia/internal/store"
)

func isDossierCommand(command string) bool { return strings.HasPrefix(command, "dossiers ") }

func validateDossierOptions(o options) error {
	if o.from != "" || o.run != "" || o.reportHash != "" || o.reviewer != "" || o.attest || o.authorize || o.confirm || o.network || o.dryRun || o.online ||
		o.position != 1 || o.ordinal >= 0 || o.recordVersion != "" || o.targetVersion != "" || o.locator != "" || o.evidence != "" || o.revision < 0 {
		return errors.New("unsupported dossier options")
	}
	switch o.command {
	case "dossiers create", "dossiers revise", "dossiers edit":
		if o.file == "" || o.identity != "" || o.revision != 0 {
			return errors.New("provide the portable authoring document with --file")
		}
	case "dossiers template":
		if o.identity == "" || o.revision != 0 {
			return errors.New("choose a template with --id")
		}
	case "dossiers pick", "dossiers add-evidence":
		if o.record == "" || o.revision != 0 {
			return errors.New("specify the reference with --record")
		}
		if o.command == "dossiers add-evidence" && (o.identity == "" || o.flags["json"] == "true") {
			return errors.New("guided evidence attachment requires --id and interactive choices")
		}
		if o.command == "dossiers pick" && o.identity != "" {
			return errors.New("pick takes --record, not a dossier slug")
		}
	case "dossiers list":
		if o.identity != "" || o.revision != 0 {
			return errors.New("list operates on the selected library")
		}
	case "dossiers show", "dossiers export", "dossiers validate", "dossiers submit", "dossiers review", "dossiers publish", "dossiers withdraw":
		if !dossiers.Slug(o.identity) {
			return errors.New("select a dossier slug with --id")
		}
		if (o.command == "dossiers review" || o.command == "dossiers publish" || o.command == "dossiers withdraw") && o.flags["json"] == "true" {
			return errors.New("review, publication and withdrawal require interactive inspection and confirmation")
		}
	default:
		return errors.New("unknown dossier command; see --help")
	}
	if o.file != "" && o.command != "dossiers create" && o.command != "dossiers revise" && o.command != "dossiers edit" {
		return errors.New("--file requires dossier create or revise")
	}
	if (o.record != "" || o.source != "" || o.edition != "") && o.command != "dossiers pick" && o.command != "dossiers add-evidence" {
		return errors.New("reference selectors require dossier pick or add-evidence")
	}
	return nil
}

func runDossiers(ctx context.Context, o options, cfg config.Config, registry *catalog.Registry, in io.Reader, out io.Writer) (int, error) {
	if o.command == "dossiers template" {
		d, err := dossiers.Template(o.identity)
		if err != nil {
			return 0, err
		}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "\t")
		return 0, enc.Encode(d)
	}
	t := terminal{ctx, bufio.NewScanner(in), out}
	op, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	write := o.command != "dossiers list" && o.command != "dossiers show" && o.command != "dossiers export" && o.command != "dossiers validate" && o.command != "dossiers pick"
	s, err := store.Open(op, cfg.DataDir, write, false)
	if err != nil {
		return 0, err
	}
	defer s.Close()
	if err := s.CheckSchema(op); err != nil {
		return 0, err
	}
	if err := s.CheckRegistry(op, registry); err != nil {
		return 0, err
	}
	if !cfg.JSON && o.command != "dossiers export" {
		fmt.Fprintf(out, "Library: %s\n", terminalText(cfg.DataDir))
	}
	switch o.command {
	case "dossiers list":
		list, err := s.DossierAdminList(op)
		if err != nil {
			return 0, err
		}
		if cfg.JSON {
			return output(out, list), nil
		}
		if len(list) == 0 {
			fmt.Fprintln(out, "No dossiers have been created.")
		}
		for _, c := range list {
			fmt.Fprintf(out, "%s\tRevision %d (%s)\tPublished revision %d\t%s\n", c.Slug, c.Number, c.State, c.Published, terminalText(c.Title))
		}
		return 0, nil
	case "dossiers create", "dossiers edit", "dossiers revise":
		file, err := os.Open(o.file)
		if err != nil {
			return 0, err
		}
		d, err := dossiers.Read(file)
		if err := errors.Join(err, file.Close()); err != nil {
			return 0, err
		}
		return saveDossier(op, s, cfg, out, d, o.command != "dossiers create")
	case "dossiers pick", "dossiers add-evidence":
		items, err := s.DossierChoices(op, o.record, o.source, o.edition)
		if err != nil {
			return 0, err
		}
		if len(items) == 0 {
			return 0, errors.New("no currently permitted exact passage or external entry matched")
		}
		if cfg.JSON {
			return output(out, items), nil
		}
		for i, p := range items {
			fmt.Fprintf(out, "%d. %s · %s · %s · %s\n", i+1, terminalText(p.Work), terminalText(p.Edition), terminalText(p.Locator), terminalText(p.Role))
			if p.Ordinal != nil {
				fmt.Fprintf(out, "   %s · %s · passage %d\n", p.Citation, p.Version, *p.Ordinal)
			}
		}
		if o.command == "dossiers pick" {
			return 0, nil
		}
		d, err := s.Dossier(op, o.identity, 0, false)
		if err != nil {
			return 0, err
		}
		cancel()
		return attachDossierEvidence(t, s, cfg, d.Input, items)
	}
	d, err := s.Dossier(op, o.identity, o.revision, o.command == "dossiers withdraw")
	if err != nil {
		return 0, err
	}
	cancel()
	if o.command == "dossiers export" {
		return output(out, d.Input), nil
	}
	if o.command == "dossiers validate" {
		if err := store.ValidateDossier(d); err != nil {
			return 0, err
		}
		if cfg.JSON {
			return output(out, map[string]any{"status": "valid", "number": d.Number, "digest": d.Digest}), nil
		}
		fmt.Fprintf(out, "Revision %d is structurally valid. SHA-256 %s. Qualified review remains a separate decision.\n", d.Number, d.Digest)
		return 0, nil
	}
	if o.command == "dossiers show" && cfg.JSON {
		d.Context = nil
		for i := range d.Sections {
			for j := range d.Sections[i] {
				d.Sections[i][j].Document.Original = ""
				d.Sections[i][j].Quote = ""
			}
		}
		return output(out, d), nil
	}
	printDossier(out, d)
	if o.command == "dossiers show" {
		return 0, nil
	}
	return decideDossier(t, s, cfg, d, o.command)
}

func saveDossier(ctx context.Context, s *store.Store, cfg config.Config, out io.Writer, input dossiers.Input, revise bool) (int, error) {
	d, err := s.SaveDossier(ctx, input, revise)
	if err != nil {
		return 0, err
	}
	if cfg.JSON {
		return output(out, d), nil
	}
	_, err = fmt.Fprintf(out, "Private draft %s revision %d. SHA-256 %s.\n", d.Input.Slug, d.Number, d.Digest)
	return 0, err
}

func attachDossierEvidence(t terminal, s *store.Store, cfg config.Config, d dossiers.Input, choices []store.DossierChoice) (int, error) {
	selected, err := t.ask("Exact passage number: ")
	if err != nil {
		return 0, err
	}
	index, err := strconv.Atoi(selected)
	if err != nil || index < 1 || index > len(choices) {
		return 0, errors.New("invalid evidence choice")
	}
	for _, section := range d.Sections {
		fmt.Fprintf(t.out, "  %s · %s\n", section.ID, terminalText(section.Title))
	}
	id, err := t.ask("Section ID: ")
	if err != nil {
		return 0, err
	}
	i := -1
	for n, section := range d.Sections {
		if section.ID == id {
			i = n
			break
		}
	}
	if i < 0 {
		return 0, errors.New("unknown dossier section")
	}
	rel, err := t.ask("Relationship (supports, responds, context, related, counterposition, qualification or explanation): ")
	if err != nil {
		return 0, err
	}
	reason, err := t.ask("Reason for attaching this exact source: ")
	if err != nil {
		return 0, err
	}
	note, err := t.ask("Relevant source context and qualifications: ")
	if err != nil {
		return 0, err
	}
	d.Sections[i].Evidence = append(d.Sections[i].Evidence, dossiers.Evidence{Target: choices[index-1].Target, Relation: rel, Reason: reason, Context: note})
	op, cancel := context.WithTimeout(t.ctx, cfg.Timeout)
	defer cancel()
	return saveDossier(op, s, cfg, t.out, d, true)
}

func printDossier(out io.Writer, d store.Dossier) {
	f := func(label, value string) {
		if value != "" {
			fmt.Fprintf(out, "%s: %s\n", label, terminalText(value))
		}
	}
	fmt.Fprintf(out, "%s · revision %d · %s\nSHA-256 %s\n", d.Input.Slug, d.Number, d.State, d.Digest)
	f("Title", d.Input.Title)
	f("Arabic title", d.Input.Arabic)
	f("Editorial author", d.Input.Author)
	f("Reviewer", d.Reviewer)
	f("Review date", d.ReviewedAt)
	f("Review findings", d.ReviewFindings)
	f("Research "+d.Input.Kind, d.Input.Question)
	f("Claim attribution", d.Input.Attribution)
	f("Scope", d.Input.Scope)
	f("Coverage limitations", d.Input.Limitations)
	if d.Synthetic {
		fmt.Fprintln(out, "Synthetic development dossier.")
	}
	for i, section := range d.Input.Sections {
		fmt.Fprintf(out, "\n%s (%s)\n", terminalText(section.Title), section.Kind)
		f("Editorial", section.Editorial)
		for _, part := range d.Sections[i] {
			f("Relationship", part.Relation)
			f("Editorial reason", part.Reason)
			f("Context", part.Context)
			f("Availability", part.Status)
			if !part.Available {
				continue
			}
			if part.Link.ID != "" {
				f("External metadata", part.Link.Description)
				f("Provider", part.Link.Source)
				f("Verified", part.Link.Verified)
				f("Original link", part.Link.URL)
				continue
			}
			doc := part.Document
			f("Exact source", strings.Join([]string{doc.Work, doc.Edition, doc.Locator, doc.UpstreamVersion}, " · "))
			f("Author", doc.Author)
			f("Editor", part.Editor)
			f("Translator", doc.Translator)
			f("Source locator", "/documents/"+doc.ID+"/versions/"+doc.Version)
			f("Original provider", doc.SourceURL)
			f("Preserved original passage", doc.Original)
			if part.Excerpt != nil {
				f("Selected contiguous excerpt", part.Quote)
			}
			if part.ContextRange != nil {
				fmt.Fprintf(out, "Reviewed context byte range: %d–%d within the complete original above.\n", part.ContextRange.Start, part.ContextRange.End)
			}
			f("Notice", doc.Notice)
			fmt.Fprintf(out, "Current display: allowed · print export: %t\n", part.CanPrint)
		}
	}
	for _, record := range d.Context {
		f("Complete source record", record.Version)
		for _, passage := range record.Passages {
			f(passage.Role+" ("+passage.Language+")", passage.Original)
		}
	}
	if d.ContextLimited {
		fmt.Fprintln(out, "Terminal context limit reached. Inspect the remaining exact source records before deciding.")
	}

}

func decideDossier(t terminal, s *store.Store, cfg config.Config, d store.Dossier, command string) (int, error) {
	var actor, findings string
	var err error
	action := strings.TrimPrefix(command, "dossiers ")
	switch action {
	case "review":
		action, err = t.ask("Decision (reviewed or changes-requested): ")
		if err != nil {
			return 0, err
		}
		if action != "reviewed" && action != "changes-requested" {
			return 0, errReviewCancelled
		}
		if err = t.confirm("Confirm you are qualified for this material and assessed framing, attribution, relevance, context, counterpositions and permissions. Check that editorial fields contain no copied source bodies.", "qualified"); err != nil {
			return 0, err
		}
		actor, err = t.ask("Actual reviewer name: ")
		if err != nil {
			return 0, err
		}
		findings, err = t.ask("Record your substantive review findings: ")
		if err != nil {
			return 0, err
		}
	case "publish", "withdraw":
		actor, err = t.ask("Actual authorizing operator name: ")
		if err != nil {
			return 0, err
		}
		if action == "withdraw" {
			findings, err = t.ask("Reason for withdrawal: ")
			if err != nil {
				return 0, err
			}
		}
		if err = t.confirm("Authorize "+action+" for the exact dossier revision shown?", action); err != nil {
			return 0, err
		}
	}
	op, cancel := context.WithTimeout(t.ctx, cfg.Timeout)
	defer cancel()
	if err := s.DossierChange(op, d.Input.Slug, d.Number, d.Digest, action, actor, findings); err != nil {
		return 0, err
	}
	fmt.Fprintf(t.out, "%s revision %d: %s recorded.\n", d.Input.Slug, d.Number, action)
	return 0, nil
}
