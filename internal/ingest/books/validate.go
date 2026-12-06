// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/books/validate.go

// Package books reads and verifies bounded structured book editions.
package books

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"unicode/utf8"

	model "github.com/lex0de/shiapedia/internal/books"
	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/rights"
)

// Report binds artifact-derived inventories and exact canonical record hashes.
type Report struct {
	VolumeIDs, SectionIDs, PageMarkers                          []string
	Records, Sections, Volumes, Pages, Notes, References        int
	DatasetSHA256, InventorySHA256, SectionSHA256, HeaderSHA256 string
}

// Validate parses either a pinned OpenITI artifact or a local structured edition.
func Validate(ctx context.Context, r io.Reader, s catalog.Source, head func(hadith.Header) error, emit func(hadith.Record) error) (Report, error) {
	return validate(ctx, r, s, head, emit, true)
}

// Inventory derives structural pins for a proposed book edition without admitting it.
func Inventory(ctx context.Context, r io.Reader, s catalog.Source) (Report, error) {
	if s.Book == nil {
		return Report{}, fmt.Errorf("book specification required")
	}
	return validate(ctx, r, s, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil }, false)
}

func validate(ctx context.Context, r io.Reader, s catalog.Source, head func(hadith.Header) error, emit func(hadith.Record) error, pinned bool) (Report, error) {
	spec := s.LocalEdition()
	isWriting := s.Writing != nil
	var result Report
	if spec == nil || spec.MaxBytes < 1 || spec.MaxBytes > 256<<20 {
		return result, fmt.Errorf("missing or invalid book artifact bounds")
	}
	digest, inventory, chapterKeys := sha256.New(), sha256.New(), sha256.New()
	ids, pages := map[string]bool{}, map[string]bool{}
	usedVolumes, usedSections := map[string]bool{}, map[string]bool{}
	sections := map[string]bool{}
	var header hadith.Header
	acceptHeader := func(h hadith.Header) error {
		if h.Format != spec.Format || h.CollectionID != spec.CollectionID || h.EditionID != spec.EditionID || h.Language != spec.Language || h.Version != spec.Version || h.Book == nil || len(h.Book.Volumes) < 1 || len(h.Book.Volumes) > 500 || len(h.Sections) > 5000 {
			return fmt.Errorf("book header does not match pinned edition")
		}
		volumes := map[string]bool{}
		for _, v := range h.Book.Volumes {
			if !catalog.ValidID(v) || volumes[v] {
				return fmt.Errorf("invalid volume %q", v)
			}
			volumes[v] = true
		}
		depths := map[string]int{}
		for i, v := range h.Sections {
			if v.Kind != "section" || !catalog.ValidID(v.ID) || sections[v.ID] || v.Position != i+1 || v.Parent != "" && !sections[v.Parent] {
				return fmt.Errorf("invalid section hierarchy")
			}
			if v.Parent != "" {
				depths[v.ID] = depths[v.Parent] + 1
				if depths[v.ID] > 16 {
					return fmt.Errorf("section hierarchy exceeds 16 levels")
				}
			}
			result.SectionIDs = append(result.SectionIDs, v.ID)
			sections[v.ID] = true
			fmt.Fprintln(chapterKeys, v.ID)
		}
		result.VolumeIDs = append([]string(nil), h.Book.Volumes...)
		header = h
		result.Volumes, result.Sections = len(volumes), len(sections)
		for v := range usedVolumes {
			if !volumes[v] {
				return fmt.Errorf("volume %q absent from inventory", v)
			}
		}
		for v := range usedSections {
			if !sections[v] {
				return fmt.Errorf("section %q absent from inventory", v)
			}
		}
		result.HeaderSHA256 = hash(h)
		return head(h)
	}
	acceptRecord := func(v hadith.Record) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if v.Speaker != nil {
			return fmt.Errorf("hadith speaker metadata outside a hadith edition")
		}
		loc := v.Location
		if loc == nil || !catalog.ValidID(v.ID) || ids[v.ID] || v.Position != result.Records+1 || result.Records >= 100000 || !catalog.ValidID(loc.Volume) || !catalog.ValidID(v.Chapter) || len(v.Passages) == 0 || len(v.Passages) > 64 || len(v.Relations) > 32 || v.URL != "" && !catalog.SafeURL(v.URL) {
			return fmt.Errorf("invalid book record %q", v.ID)
		}
		if spec.Format != "openiti-markdown" && (loc.FirstLine != 0 || loc.LastLine != 0) {
			return fmt.Errorf("source line bounds require OpenITI")
		}
		if err := loc.Semantic.Validate(); err != nil {
			return err
		}
		switch loc.Basis {
		case "print", "digital":
			if !catalog.ValidID(loc.Page) {
				return fmt.Errorf("missing page identity")
			}
			key := loc.Volume + "\x00" + loc.Page + "\x00" + loc.Basis
			if !pages[key] {
				result.PageMarkers = append(result.PageMarkers, loc.Basis+" "+loc.Volume+"/"+loc.Page)
				pages[key] = true
			}
		case "section":
			if loc.Page != "" {
				return fmt.Errorf("section-based locator has a page")
			}
		default:
			return fmt.Errorf("unknown pagination basis")
		}
		if isWriting {
			if err := validateWriting(s, v); err != nil {
				return err
			}
		} else if v.Writing != nil {
			return fmt.Errorf("writing metadata outside a writing edition")
		}
		for i, p := range v.Passages {
			if p.Text == "" || len(p.Text) > 256<<10 || p.SourceID != s.ID || p.Language != spec.Language || p.Detail != nil || p.Permissions.Validate() != nil || !p.Permissions.Allows("fetch", "store") {
				return fmt.Errorf("invalid original component")
			}
			if !isWriting && i == 0 {
				if p.Role != "body" && p.Role != "heading" && p.Role != "editorial" && !(spec.OpenITIProfile == "imami-2026-v3" && p.Role == "note") || !p.Permissions.Allows("display") {
					return fmt.Errorf("invalid primary passage")
				}
			} else if !isWriting && p.Role != "note" && p.Role != "reference" {
				return fmt.Errorf("invalid annotation")
			}
			if p.Role == "note" {
				result.Notes++
			}
		}
		refOrdinals := map[int]bool{}
		for _, ref := range loc.References {
			if ref.Ordinal < 1 || ref.Ordinal >= len(v.Passages) || refOrdinals[ref.Ordinal] || v.Passages[ref.Ordinal].Role != "reference" {
				return fmt.Errorf("missing reference original")
			}
			if err := validateReference(ref, isWriting); err != nil {
				return err
			}
			refOrdinals[ref.Ordinal] = true
			result.References++
		}
		for _, rel := range v.Relations {
			if (rel.Kind != "translation" && (!isWriting || !writingRelationship(rel.Kind))) || !rel.Verified || !catalog.ValidID(rel.TargetVersion) || rel.Evidence == "" {
				return fmt.Errorf("unverified passage alignment")
			}
		}
		ids[v.ID] = true
		usedVolumes[loc.Volume] = true
		usedSections[v.Chapter] = true
		result.Records++
		fmt.Fprintln(inventory, v.ID)
		fmt.Fprintf(digest, "%s\x00%s\n", v.ID, hash(v))
		return emit(v)
	}
	limit := &io.LimitedReader{R: r, N: spec.MaxBytes + 1}
	scanner := bufio.NewScanner(limit)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var err error
	if spec.Format == "thaqalayn-devotion-html" {
		err = devotion(ctx, limit, s, acceptHeader, acceptRecord)
	} else if spec.Format == "original-pdf" {
		err = publication(ctx, limit, s, acceptHeader, acceptRecord)
	} else if spec.Format == "openiti-markdown" {
		err = openITI(ctx, scanner, s, acceptHeader, acceptRecord)
	} else {
		err = jsonLines(ctx, scanner, acceptHeader, acceptRecord)
	}
	if err != nil {
		return result, err
	}
	if limit.N == 0 || header.Book == nil {
		return result, fmt.Errorf("book artifact exceeds bound or lacks header")
	}
	for v := range usedVolumes {
		found := false
		for _, declared := range header.Book.Volumes {
			found = found || declared == v
		}
		if !found {
			return result, fmt.Errorf("unknown volume %q", v)
		}
	}
	for v := range usedSections {
		if !sections[v] {
			return result, fmt.Errorf("unknown section %q", v)
		}
	}
	result.Pages = len(pages)
	result.DatasetSHA256 = fmt.Sprintf("%x", digest.Sum(nil))
	result.InventorySHA256 = fmt.Sprintf("%x", inventory.Sum(nil))
	result.SectionSHA256 = fmt.Sprintf("%x", chapterKeys.Sum(nil))
	if result.Records == 0 || result.Sections == 0 {
		return result, fmt.Errorf("book has no reading units or sections")
	}
	if pinned && (result.Records != spec.ExpectedRecords || result.Volumes != spec.Volumes || result.Sections != spec.ExpectedChapters || result.InventorySHA256 != spec.InventorySHA256 || result.SectionSHA256 != spec.ChapterInventory) {
		return result, fmt.Errorf("book inventory differs from publication pins")
	}
	return result, ctx.Err()
}

func validateReference(r model.Reference, writing bool) error {
	switch r.Kind {
	case "quran", "hadith", "dua", "book", "source":
	case "fatwa", "article", "hadith-grade":
		if !writing {
			return fmt.Errorf("unknown reference corpus")
		}
	default:
		return fmt.Errorf("unknown reference corpus")
	}
	if r.TargetOrdinal != nil && (r.Kind != "hadith-grade" || r.State != "verified-local" || *r.TargetOrdinal < 0 || *r.TargetOrdinal > 63) ||
		r.Kind == "hadith-grade" && r.State == "verified-local" && r.TargetOrdinal == nil {
		return fmt.Errorf("a local grading reference requires an exact assessment ordinal")
	}
	valid := false
	switch r.State {
	case "verified-local":
		valid = r.Kind != "source" && catalog.ValidID(r.Target) && r.Evidence != ""
	case "verified-external":
		valid = catalog.SafeURL(r.Target) && r.Evidence != ""
	case "unresolved", "ambiguous":
		valid = r.Target == ""
	}
	if !valid {
		return fmt.Errorf("invalid reference resolution")
	}
	return nil
}

func hash(value any) string { b, _ := json.Marshal(value); return fmt.Sprintf("%x", sha256.Sum256(b)) }

func decode(line []byte, out any) error {
	if !utf8.Valid(line) {
		return fmt.Errorf("invalid UTF-8")
	}
	if err := catalog.ValidateJSON(line); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(line))
	d.DisallowUnknownFields()
	return d.Decode(out)
}

func jsonLines(ctx context.Context, s *bufio.Scanner, h func(hadith.Header) error, r func(hadith.Record) error) error {
	var header hadith.Header
	if !s.Scan() {
		return fmt.Errorf("missing JSONL book header")
	}
	if err := decode(s.Bytes(), &header); err != nil {
		return err
	}
	if err := h(header); err != nil {
		return err
	}
	for n := 2; s.Scan(); n++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		var record hadith.Record
		if err := decode(s.Bytes(), &record); err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}
		if err := r(record); err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}
	}
	return s.Err()
}

func copiedPermissions(p rights.Permissions) rights.Permissions {
	out := make(rights.Permissions, len(p))
	for key, value := range p {
		out[key] = value
	}
	return out
}
