// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/hadith/validate.go

// Package hadith reads bounded, explicitly identified local JSONL exports.
package hadith

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/lex0de/shiapedia/internal/catalog"
	model "github.com/lex0de/shiapedia/internal/hadith"
	dua "github.com/lex0de/shiapedia/internal/ingest/dua"
)

// ParserVersion changes only when this export contract or integrity rules change.
const ParserVersion = "hadith-jsonl-v1"

// Report binds inventory, complete original records and the source table of contents.
type Report struct {
	Volumes                                                                       int `json:",omitempty"`
	Pages                                                                         int `json:",omitempty"`
	References                                                                    int `json:",omitempty"`
	Repetitions                                                                   int `json:",omitempty"`
	Contexts                                                                      int `json:",omitempty"`
	Transliterations                                                              int `json:",omitempty"`
	Records, Books, Chapters, Notes, Grades, VerifiedMappings, UnresolvedMappings int
	DatasetSHA256, InventorySHA256, HeaderSHA256                                  string
	Coverage                                                                      string
}

// Hash hashes canonical containers while retaining every original string byte.
func Hash(v any) string { b, _ := json.Marshal(v); h := sha256.Sum256(b); return fmt.Sprintf("%x", h) }

func decode(b []byte, out any) error {
	if !utf8.Valid(b) {
		return fmt.Errorf("invalid UTF-8")
	}
	if err := catalog.ValidateJSON(b); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(out)
}

// Validate streams one bounded record at a time and checks the pinned inventory.
// Number gaps and repeated texts are deliberately not treated as missing reports.
func Validate(ctx context.Context, r io.Reader, spec *catalog.HadithSource, source string, emitHeader func(model.Header) error, emit func(model.Record) error) (Report, error) {
	var report Report
	if spec == nil {
		return report, fmt.Errorf("missing hadith specification")
	}
	isDua := spec.Format == "salafipedia-dua-jsonl-v1"
	limited := &io.LimitedReader{R: r, N: spec.MaxBytes + 1}
	scanner := bufio.NewScanner(limited)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	if !scanner.Scan() {
		return report, fmt.Errorf("missing export header")
	}
	var h model.Header
	if err := decode(scanner.Bytes(), &h); err != nil {
		return report, err
	}
	if h.Book != nil || h.Format != spec.Format || h.CollectionID != spec.CollectionID || h.EditionID != spec.EditionID || h.Language != spec.Language || h.Version != spec.Version || len(h.Sections) > 5000 {
		return report, fmt.Errorf("export edition/header mismatch")
	}
	chapterInventory := sha256.New()
	sections := map[string]model.Section{}
	for i, s := range h.Sections {
		if !catalog.ValidID(s.ID) || s.Position != i+1 || (!isDua && !model.ValidNumber(s.Number)) || isDua && !validLocator(s.Number) || (s.Arabic == "" && s.English == "") {
			return report, fmt.Errorf("invalid section identity/order")
		}
		if _, ok := sections[s.ID]; ok {
			return report, fmt.Errorf("duplicate section")
		}
		if isDua {
			if s.Kind != "chapter" || s.Parent != "" {
				return report, fmt.Errorf("invalid dua chapter")
			}
			report.Chapters++
		} else if s.Kind == "book" && s.Parent == "" {
			report.Books++
		} else if p, ok := sections[s.Parent]; s.Kind == "chapter" && ok && p.Kind == "book" {
			report.Chapters++
		} else {
			return report, fmt.Errorf("section ownership mismatch")
		}
		sections[s.ID] = s
		fmt.Fprintln(chapterInventory, s.ID)
	}
	if isDua && (!spec.Synthetic || spec.ExpectedChapters > 0) && (spec.ExpectedChapters != report.Chapters || fmt.Sprintf("%x", chapterInventory.Sum(nil)) != spec.ChapterInventory) {
		return report, fmt.Errorf("dua chapter inventory mismatch")
	}
	if err := emitHeader(h); err != nil {
		return report, err
	}
	report.HeaderSHA256 = Hash(h)
	report.Coverage = spec.Coverage
	ids := map[string]bool{}
	digest, inventory := sha256.New(), sha256.New()
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		if report.Records >= spec.ExpectedRecords {
			return report, fmt.Errorf("unexpected extra record")
		}
		var v model.Record
		if err := decode(scanner.Bytes(), &v); err != nil {
			return report, err
		}
		if speaker := v.Speaker; speaker != nil {
			if isDua || strings.TrimSpace(speaker.Name) == "" || len(speaker.Name) > 256 || len(speaker.Reference) > 2048 || strings.TrimSpace(speaker.Reference) == "" || speaker.AgentID != "" && !catalog.ValidID(speaker.AgentID) {
				return report, fmt.Errorf("invalid reported-speaker attribution")
			}
		}
		if v.Location != nil || v.Writing != nil {
			return report, fmt.Errorf("unexpected book locator")
		}
		book, ok := sections[v.Book]
		validSection := ok && book.Kind == "book"
		if isDua {
			chapter, exists := sections[v.Chapter]
			validSection = v.Book == "" && exists && chapter.Kind == "chapter"
			for _, p := range v.Passages {
				if p.Role == "chapter-title" && p.Text != chapter.Arabic && p.Text != chapter.English {
					return report, fmt.Errorf("chapter title differs from identified source section")
				}
			}
			if err := dua.Record(v, spec.Language); err != nil {
				return report, err
			}
		} else if v.Attribution != "" {
			return report, fmt.Errorf("unexpected attribution field")
		}
		if !catalog.ValidID(v.ID) || ids[v.ID] || v.Position != report.Records+1 || !validSection || !isDua && len(v.Numbers) == 0 || len(v.Numbers) > 16 || len(v.Passages) == 0 || len(v.Passages) > 128 || len(v.Relations) > 64 {
			return report, fmt.Errorf("record identity/order/ownership mismatch")
		}
		if !isDua && v.Chapter != "" {
			chapter, ok := sections[v.Chapter]
			if !ok || chapter.Kind != "chapter" || chapter.Parent != v.Book {
				return report, fmt.Errorf("chapter belongs to another book")
			}
		}
		if v.URL != "" && !catalog.SafeURL(v.URL) {
			return report, fmt.Errorf("unsafe record URL")
		}
		ids[v.ID] = true
		local := map[string]bool{}
		for _, n := range v.Numbers {
			key := n.Scheme + "\x00" + n.Value
			if !catalog.ValidID(n.Scheme) || (!isDua && !model.ValidNumber(n.Value) || isDua && (n.Value == "" || !validLocator(n.Value))) || local[key] {
				return report, fmt.Errorf("duplicate or malformed numbering")
			}
			local[key] = true
		}
		bodies := 0
		for ordinal, p := range v.Passages {
			if !isDua && ordinal == 0 && p.Role != "continuous" && p.Role != "isnad" && p.Role != "matn" {
				return report, fmt.Errorf("first passage must be source-identified report text")
			}
			if p.Text == "" || len(p.Text) > 256<<10 || p.SourceID != source || (p.Language != spec.Language && !(p.Role == "note" && (p.Language == "ar" || p.Language == "en" || p.Language == "fa")) && (!isDua || ordinal == 0 || p.Language != "en" && p.Language != "fa" && p.Language != "ar" && p.Language != "ar-Latn")) || p.Permissions.Validate() != nil || !p.Permissions.Allows("fetch", "store") {
				return report, fmt.Errorf("component provenance/permissions invalid")
			}
			if isDua {
				switch p.Role {
				case "arabic", "translation":
					bodies++
				case "transliteration":
					bodies++
					report.Transliterations++
				case "context":
					report.Contexts++
				case "reference":
					report.References++
				case "repetition":
					report.Repetitions++
				case "grade":
					report.Grades++
				case "note":
					report.Notes++
				}
				continue
			}
			if p.Detail != nil {
				return report, fmt.Errorf("unexpected dua metadata")
			}
			switch p.Role {
			case "continuous", "isnad", "matn":
				bodies++
				if !p.Permissions.Allows("display", "index") {
					return report, fmt.Errorf("body requires display/index permission")
				}
			case "note":
				report.Notes++
			case "narrator":
			case "grade":
				report.Grades++
				if p.Verification != "verified" && p.Verification != "unverified" {
					return report, fmt.Errorf("grade verification missing")
				}
				if p.Revision == "" || p.Verification == "verified" && (p.Scholar == "" || p.Work == "" || p.Reference == "") {
					return report, fmt.Errorf("grade attribution incomplete")
				}
			default:
				return report, fmt.Errorf("unsupported passage role")
			}
		}
		if bodies == 0 {
			return report, fmt.Errorf("missing original report body")
		}
		for _, rel := range v.Relations {
			if !catalog.ValidID(rel.TargetVersion) || rel.Evidence == "" || (!isDua && rel.Kind != "translation" && rel.Kind != "parallel" && rel.Kind != "related" && rel.Kind != "unresolved") || rel.Kind == "translation" && !rel.Verified {
				return report, fmt.Errorf("unverified translation mapping")
			}
			if rel.Verified {
				report.VerifiedMappings++
			} else {
				report.UnresolvedMappings++
			}
		}
		if err := emit(v); err != nil {
			return report, err
		}
		report.Records++
		fmt.Fprintf(digest, "%s\x00%s\n", v.ID, Hash(v))
		fmt.Fprintln(inventory, v.ID)
	}
	if err := scanner.Err(); err != nil {
		return report, err
	}
	if limited.N == 0 {
		return report, fmt.Errorf("artifact exceeds edition bound")
	}
	report.DatasetSHA256 = fmt.Sprintf("%x", digest.Sum(nil))
	report.InventorySHA256 = fmt.Sprintf("%x", inventory.Sum(nil))
	if report.Records != spec.ExpectedRecords || report.InventorySHA256 != spec.InventorySHA256 {
		return report, fmt.Errorf("edition inventory mismatch; gaps cannot be inferred from numeric sequences")
	}
	return report, ctx.Err()
}

func validLocator(s string) bool { return len(s) <= 128 && strings.IndexFunc(s, unicode.IsControl) < 0 }
