// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/hadith/thaqalayn.go

package hadith

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lex0de/shiapedia/internal/catalog"
	model "github.com/lex0de/shiapedia/internal/hadith"
)

type chapterExport struct {
	Hadiths []struct {
		ID, Number, NumberByBook int
		TextEnglish              string `json:"text_en"`
		TextArabic               string `json:"text_ar"`
		Footnotes                []json.RawMessage
		Gradings                 []struct {
			Arabic    string `json:"grade_ar"`
			Reference string `json:"reference_en"`
			Author    struct {
				Name string `json:"name_en"`
			}
		}
	} `json:"hadiths"`
	Chapter struct {
		Number  int
		English string `json:"name_en"`
		Arabic  string `json:"name_ar"`
		Section struct {
			Number int
			Volume struct {
				Number int
				Book   struct{ Number int }
			}
		} `json:"book_section"`
	}
}

// Chapter reads only the public page's embedded data. It never executes scripts,
// requests an API, infers chain boundaries or uses generated summaries. Changed
// layouts, unknown string references and nonempty unsupported notes fail closed.
func Chapter(ctx context.Context, r io.Reader, source catalog.Source, head func(model.Header) error, emit func(model.Record) error) (Report, error) {
	spec := source.Hadith
	if spec == nil || spec.MaxBytes > 8<<20 {
		return Report{}, fmt.Errorf("bounded chapter specification required")
	}
	b, err := io.ReadAll(io.LimitReader(r, spec.MaxBytes+1))
	if err != nil || int64(len(b)) > spec.MaxBytes || !utf8.Valid(b) {
		return Report{}, fmt.Errorf("invalid chapter artifact: %w", err)
	}
	data, err := publicObject(b, false)
	if err != nil {
		return Report{}, err
	}
	var chapter chapterExport
	if err = json.Unmarshal(data, &chapter); err != nil {
		return Report{}, err
	}
	// This adapter's initial investigated edition is a single complete chapter.
	// Public chapter zero is a real upstream locator, never renumbered to one.
	if chapter.Chapter.Number != 0 || chapter.Chapter.Section.Number != 1 || chapter.Chapter.Section.Volume.Number != 1 || chapter.Chapter.Section.Volume.Book.Number != 1 || len(chapter.Hadiths) != spec.ExpectedRecords {
		return Report{}, fmt.Errorf("chapter identity/inventory mismatch")
	}
	header := model.Header{Format: spec.Format, CollectionID: spec.CollectionID, EditionID: spec.EditionID, Language: spec.Language, Version: spec.Version, Sections: []model.Section{{ID: "intelligence", Kind: "book", Number: "1", Arabic: chapter.Chapter.Arabic, English: chapter.Chapter.English, Position: 1}, {ID: "chapter-0", Parent: "intelligence", Kind: "chapter", Number: "0", Arabic: chapter.Chapter.Arabic, English: chapter.Chapter.English, Position: 2}}}
	var export bytes.Buffer
	encoder := json.NewEncoder(&export)
	if err := encoder.Encode(header); err != nil {
		return Report{}, err
	}
	for i, h := range chapter.Hadiths {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		if h.ID < 1 || h.Number != i+1 || len(h.Footnotes) != 0 {
			return Report{}, fmt.Errorf("unsupported report order or notes")
		}
		text := h.TextArabic
		if spec.Language == "en" {
			text = h.TextEnglish
		}
		if text == "" || strings.HasPrefix(text, "$") {
			return Report{}, fmt.Errorf("missing original report text")
		}
		v := model.Record{ID: fmt.Sprintf("hadith-%d", h.ID), Position: i + 1, Book: "intelligence", Chapter: "chapter-0", URL: fmt.Sprintf("https://thaqalayn.com/hadith/1/1/0/%d", h.Number), Numbers: []model.Number{{Scheme: "thaqalayn-volume-section-report", Value: fmt.Sprintf("1/1/%d", h.Number)}, {Scheme: "thaqalayn-chapter-0", Value: strconv.Itoa(h.Number)}}, Passages: []model.Component{{Role: "continuous", Text: text, Language: spec.Language, SourceID: source.ID, Permissions: source.Rights.Permissions}}}
		// Original Arabic grading terms stay separately attributed. No inferred
		// English equivalent, generated grade or split at the provider's matn_index.
		if spec.Language == "ar" {
			for _, g := range h.Gradings {
				if g.Arabic == "" || g.Reference == "" || g.Author.Name == "" {
					return Report{}, fmt.Errorf("incomplete grading provenance")
				}
				v.Passages = append(v.Passages, model.Component{Role: "grade", Text: g.Arabic, Language: "ar", SourceID: source.ID, Permissions: source.Rights.Permissions, Scholar: g.Author.Name, Reference: g.Reference, Revision: spec.Version, Work: g.Reference, Verification: "unverified"})
			}
		}
		if err := encoder.Encode(v); err != nil {
			return Report{}, err
		}
	}
	return Validate(ctx, &export, spec, source.ID, head, emit)
}

func publicObject(b []byte, devotion bool) ([]byte, error) {
	mode := "hadith"
	if devotion {
		mode = "devotion"
	}
	return publicObjectKind(b, mode)
}

func publicObjectKind(b []byte, mode string) ([]byte, error) {
	devotion := mode == "devotion"
	var stream []byte
	for _, part := range bytes.Split(b, []byte("<script"))[1:] {
		_, body, ok := bytes.Cut(part, []byte(">"))
		if !ok {
			continue
		}
		body, _, ok = bytes.Cut(body, []byte("</script>"))
		if !ok {
			continue
		}
		prefix := []byte("self.__next_f.push(")
		if !bytes.HasPrefix(body, prefix) || !bytes.HasSuffix(body, []byte(")")) {
			continue
		}
		var push []json.RawMessage
		if json.Unmarshal(body[len(prefix):len(body)-1], &push) != nil || len(push) != 2 {
			return nil, fmt.Errorf("invalid public data framing")
		}
		var typ int
		var chunk string
		if json.Unmarshal(push[0], &typ) != nil || typ != 1 || json.Unmarshal(push[1], &chunk) != nil {
			continue
		}
		stream = append(stream, chunk...)
	}
	texts := map[string]string{}
	var records []any
	for len(stream) > 0 {
		id, rest, ok := bytes.Cut(stream, []byte(":"))
		if !ok {
			return nil, fmt.Errorf("truncated public data")
		}
		stream = rest
		if len(stream) > 0 && stream[0] == 'T' {
			length, rest, ok := bytes.Cut(stream[1:], []byte(","))
			if !ok {
				return nil, fmt.Errorf("missing text frame")
			}
			n, err := strconv.ParseUint(string(length), 16, 32)
			if err != nil || n > uint64(len(rest)) {
				return nil, fmt.Errorf("invalid text frame size")
			}
			if _, exists := texts[string(id)]; exists {
				return nil, fmt.Errorf("duplicate public text frame")
			}
			texts[string(id)] = string(rest[:n])
			stream = rest[n:]
			continue
		}
		line, rest, ok := bytes.Cut(stream, []byte("\n"))
		stream = rest
		if !ok {
			stream = nil
		}
		var v any
		if json.Unmarshal(line, &v) == nil {
			records = append(records, v)
		}
	}
	var found map[string]any
	var visit func(any, int) error
	visit = func(v any, depth int) error {
		if depth > 128 {
			return fmt.Errorf("public data nesting exceeds bound")
		}
		switch v := v.(type) {
		case map[string]any:
			if mode == "catalogue" {
				if sections, ok := v["book_sections"].([]any); ok && len(sections) > 0 {
					if found != nil {
						return fmt.Errorf("ambiguous catalogue data")
					}
					found = v
				}
			}
			if devotion {
				if d, ok := v["dua"].(map[string]any); ok {
					if _, ok := d["DuaVerse"].([]any); ok {
						if found != nil {
							return fmt.Errorf("ambiguous devotional data")
						}
						found = d
					}
				}
			}
			if reports, ok := v["hadiths"].([]any); mode == "hadith" && ok && len(reports) > 0 {
				if _, ok := v["chapter"].(map[string]any); ok {
					if found != nil {
						return fmt.Errorf("ambiguous chapter data")
					}
					found = v
				}
			}
			for _, child := range v {
				if err := visit(child, depth+1); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range v {
				if err := visit(child, depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, v := range records {
		if err := visit(v, 0); err != nil {
			return nil, err
		}
	}
	if found == nil {
		return nil, fmt.Errorf("public chapter export absent")
	}
	if mode == "catalogue" {
		return json.Marshal(found)
	}
	key := "hadiths"
	if devotion {
		key = "DuaVerse"
	}
	for _, raw := range found[key].([]any) {
		h, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid public report")
		}
		if _, ok := h["number"].(float64); !ok {
			return nil, fmt.Errorf("original number missing")
		}
		for _, key := range []string{"text_en", "text_ar"} {
			value, present := h[key]
			if !present {
				return nil, fmt.Errorf("missing source field")
			}
			if value == nil {
				continue
			}
			text, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf("missing source text")
			}
			if strings.HasPrefix(text, "$") {
				original, ok := texts[strings.TrimPrefix(text, "$")]
				if !ok {
					return nil, fmt.Errorf("unresolved public text reference")
				}
				h[key] = original
			}
		}
	}
	return json.Marshal(found)
}

// PublicDevotion returns the original public devotional data without executing scripts.
// Callers must independently qualify its edition, rights, languages and inventory.
func PublicDevotion(b []byte) ([]byte, error) { return publicObject(b, true) }

// PublicCatalogue reads the book identity and section inventory from the retained public catalogue.
func PublicCatalogue(b []byte) ([]byte, error) { return publicObjectKind(b, "catalogue") }
