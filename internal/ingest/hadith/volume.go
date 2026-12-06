// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/hadith/volume.go

package hadith

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	model "github.com/lex0de/shiapedia/internal/hadith"
)

// Volume validates a bounded bundle of unchanged public chapter HTML files.
// The retained catalogue determines every expected chapter and report count.
// This is a local portable artifact, not an undocumented provider API.
func Volume(ctx context.Context, r io.Reader, source catalog.Source, head func(model.Header) error, emit func(model.Record) error) (Report, error) {
	spec := source.Hadith
	if spec == nil || spec.MaxBytes > 64<<20 {
		return Report{}, fmt.Errorf("volume bundle exceeds bounds")
	}
	b, err := io.ReadAll(io.LimitReader(r, spec.MaxBytes+1))
	if err != nil || int64(len(b)) > spec.MaxBytes {
		return Report{}, fmt.Errorf("invalid volume bundle size")
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return Report{}, err
	}
	if len(z.File) > 300 {
		return Report{}, fmt.Errorf("too many volume files")
	}
	files := map[string]*zip.File{}
	var total uint64
	for _, f := range z.File {
		if !f.Mode().IsRegular() || strings.ContainsAny(f.Name, "\\\x00") || strings.HasPrefix(f.Name, "/") || strings.Contains(f.Name, "..") || files[f.Name] != nil || f.UncompressedSize64 > 8<<20 {
			return Report{}, fmt.Errorf("unsafe volume entry")
		}
		total += f.UncompressedSize64
		if total > 256<<20 {
			return Report{}, fmt.Errorf("expanded volume exceeds bound")
		}
		files[f.Name] = f
	}
	read := func(name string) ([]byte, error) {
		f := files[name]
		if f == nil {
			return nil, fmt.Errorf("missing volume entry %s", name)
		}
		reader, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer reader.Close()
		data, err := io.ReadAll(io.LimitReader(reader, 8<<20+1))
		if err != nil || len(data) > 8<<20 {
			return nil, fmt.Errorf("volume entry corrupt or oversized")
		}
		return data, ctx.Err()
	}
	index, err := read("manifest.json")
	if err != nil {
		return Report{}, err
	}
	var manifest struct {
		Format int
		Pages  []struct {
			File, URL, SHA256 string
			Bytes             int
		}
	}
	if err := json.Unmarshal(index, &manifest); err != nil || manifest.Format != 1 || len(manifest.Pages) != len(files)-1 {
		return Report{}, fmt.Errorf("invalid original-page manifest")
	}
	pins := map[string]bool{}
	for _, p := range manifest.Pages {
		data, err := read(p.File)
		if err != nil {
			return Report{}, err
		}
		if pins[p.File] || p.Bytes != len(data) || fmt.Sprintf("%x", sha256.Sum256(data)) != p.SHA256 {
			return Report{}, fmt.Errorf("original page checksum differs")
		}
		pins[p.File] = true
		if p.File == "catalogue.html" {
			if p.URL != "https://thaqalayn.com/book/1" {
				return Report{}, fmt.Errorf("catalogue source differs")
			}
		} else if p.URL != "https://thaqalayn.com/"+strings.TrimSuffix(strings.ReplaceAll(p.File, "-", "/"), ".html") {
			return Report{}, fmt.Errorf("chapter source differs")
		}
	}
	data, err := read("catalogue.html")
	if err != nil {
		return Report{}, err
	}
	data, err = PublicCatalogue(data)
	if err != nil {
		return Report{}, err
	}
	var catalogue struct {
		Number   int
		Sections []struct {
			Number   int
			English  string `json:"name_en"`
			Arabic   string `json:"name_ar"`
			Chapters []struct {
				Number  int
				English string `json:"name_en"`
				Arabic  string `json:"name_ar"`
				Count   int    `json:"num_hadiths"`
			}
		} `json:"book_sections"`
	}
	if err := json.Unmarshal(data, &catalogue); err != nil || catalogue.Number != 1 {
		return Report{}, fmt.Errorf("volume catalogue differs")
	}
	header := model.Header{Format: spec.Format, CollectionID: spec.CollectionID, EditionID: spec.EditionID, Language: spec.Language, Version: spec.Version}
	var missing []int
	var records []model.Record
	used := map[string]bool{"catalogue.html": true}
	for _, section := range catalogue.Sections {
		if section.Number == 0 {
			continue
		} // Scope explicitly excludes the compiler's introduction.
		book := fmt.Sprintf("section-%d", section.Number)
		header.Sections = append(header.Sections, model.Section{ID: book, Kind: "book", Number: strconv.Itoa(section.Number), Arabic: section.Arabic, English: section.English, Position: len(header.Sections) + 1})
		for _, c := range section.Chapters {
			if err := ctx.Err(); err != nil {
				return Report{}, err
			}
			name := fmt.Sprintf("chapter-1-%d-%d.html", section.Number, c.Number)
			data, err := read(name)
			if err != nil {
				return Report{}, err
			}
			used[name] = true
			data, err = publicObject(data, false)
			if err != nil {
				return Report{}, fmt.Errorf("%s: %w", name, err)
			}
			var chunk chapterExport
			if err := json.Unmarshal(data, &chunk); err != nil {
				return Report{}, err
			}
			if chunk.Chapter.Number != c.Number || chunk.Chapter.Section.Number != section.Number || chunk.Chapter.Section.Volume.Number != 1 || chunk.Chapter.Section.Volume.Book.Number != 1 || len(chunk.Hadiths) != c.Count {
				return Report{}, fmt.Errorf("source chapter/report inventory differs: %s", name)
			}
			chapter := fmt.Sprintf("chapter-%d-%d", section.Number, c.Number)
			header.Sections = append(header.Sections, model.Section{ID: chapter, Parent: book, Kind: "chapter", Number: strconv.Itoa(c.Number), Arabic: c.Arabic, English: c.English, Position: len(header.Sections) + 1})
			for _, h := range chunk.Hadiths {
				if h.ID < 1 || h.Number < 0 {
					return Report{}, fmt.Errorf("unqualified report/footnote structure in %s", name)
				}
				text := h.TextArabic
				if spec.Language == "en" {
					text = h.TextEnglish
				}
				if text == "" || strings.HasPrefix(text, "$") {
					missing = append(missing, h.ID)
					continue
				}
				v := model.Record{ID: fmt.Sprintf("hadith-%d", h.ID), Position: len(records) + 1, Book: book, Chapter: chapter, URL: fmt.Sprintf("https://thaqalayn.com/hadith/1/%d/%d/%d", section.Number, c.Number, h.Number), Numbers: []model.Number{{Scheme: "thaqalayn-volume-section-chapter-report", Value: fmt.Sprintf("1/%d/%d/%d", section.Number, c.Number, h.Number)}, {Scheme: "thaqalayn-record-id", Value: strconv.Itoa(h.ID)}}, Passages: []model.Component{{Role: "continuous", Text: text, Language: spec.Language, SourceID: source.ID, Permissions: source.Rights.Permissions}}}
				for _, raw := range h.Footnotes {
					var note struct {
						English *string `json:"text_en"`
						Arabic  *string `json:"text_ar"`
						Author  struct {
							Name   string `json:"name_en"`
							Arabic string `json:"name_ar"`
						}
					}
					d := json.NewDecoder(bytes.NewReader(raw))
					d.DisallowUnknownFields()
					if err := d.Decode(&note); err != nil {
						return Report{}, fmt.Errorf("unsupported original note: %w", err)
					}
					if note.Author.Name == "" || note.English == nil && note.Arabic == nil {
						return Report{}, fmt.Errorf("original note attribution missing")
					}
					for _, part := range []struct {
						language string
						text     *string
					}{{"en", note.English}, {"ar", note.Arabic}} {
						if part.text != nil && *part.text != "" {
							v.Passages = append(v.Passages, model.Component{Role: "note", Text: *part.text, Language: part.language, SourceID: source.ID, Permissions: source.Rights.Permissions, Scholar: note.Author.Name, Reference: v.URL, Revision: spec.Version, Qualification: "Provider-supplied original note; any HTML is displayed as escaped literal source markup."})
						}
					}
				}
				if spec.Language == "ar" {
					for _, g := range h.Gradings {
						if g.Arabic == "" || g.Reference == "" || g.Author.Name == "" {
							return Report{}, fmt.Errorf("incomplete source grading")
						}
						v.Passages = append(v.Passages, model.Component{Role: "grade", Text: g.Arabic, Language: "ar", SourceID: source.ID, Permissions: source.Rights.Permissions, Scholar: g.Author.Name, Work: g.Reference, Reference: g.Reference, Revision: spec.Version, Verification: "unverified"})
					}
				}
				records = append(records, v)
			}
		}
	}
	if len(used) != len(files)-1 {
		return Report{}, fmt.Errorf("unexpected volume entries")
	}
	if len(missing) > 0 {
		return Report{}, fmt.Errorf("missing original %s source report IDs %v; no text may be reconstructed", spec.Language, missing)
	}
	var export bytes.Buffer
	encoder := json.NewEncoder(&export)
	if err := encoder.Encode(header); err != nil {
		return Report{}, err
	}
	for _, v := range records {
		if err := encoder.Encode(v); err != nil {
			return Report{}, err
		}
	}
	converted := *spec
	converted.MaxBytes = 256 << 20
	return Validate(ctx, &export, &converted, source.ID, head, emit)
}
