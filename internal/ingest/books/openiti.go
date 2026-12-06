// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/books/openiti.go

package books

import (
	"bufio"
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	model "github.com/lex0de/shiapedia/internal/books"
	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
)

var (
	pageTag     = regexp.MustCompile(`\bPageV([0-9]{2})P([0-9]{3})\b`)
	heading     = regexp.MustCompile(`^#{1,3} (\|+) *(.*)$`)
	analysisTag = regexp.MustCompile(`@Q[BE]@|\bms[0-9]+\b|@(?:SOC|TOP|PER|SRC|[SPT])[0-9]{2}|\bMilestone[0-9]+\b`)
)

type fragment struct {
	id, section, role, text string
	first, last             int
}

func openITI(ctx context.Context, scanner *bufio.Scanner, source catalog.Source, head func(hadith.Header) error, emit func(hadith.Record) error) error {
	spec := source.Book
	h := hadith.Header{Format: spec.Format, CollectionID: spec.CollectionID, EditionID: spec.EditionID, Language: spec.Language, Version: spec.Version, Book: &model.Header{}}
	var metadata strings.Builder
	sections := []string{}
	section := "body"
	h.Sections = append(h.Sections, hadith.Section{ID: section, Kind: "section", Position: 1})
	page := []fragment{}
	var paragraph fragment
	var pendingBytes, position, line int
	var headerEnded, editorial bool
	endnotes := false
	seenVolumes := map[string]bool{}
	volume := "unlabelled"
	unsupportedInline := "@|~"
	unpagened := spec.OpenITIProfile == "imami-2026-v4"
	ranges := map[string]*model.SemanticLocator{}
	expanded := spec.OpenITIProfile == "imami-2026-v3" || unpagened
	extended := spec.OpenITIProfile == "imami-2026-v2" || expanded
	pages, tags, headings := pageTag, analysisTag, heading
	if expanded {
		headings = regexp.MustCompile(`^#{1,3} *(\|+) *(.*)$`)
	}
	if extended {
		pages = regexp.MustCompile(`\bPageV([0-9]{2})P([0-9]{1,3})\b`)
		tags = regexp.MustCompile(analysisTag.String() + `|@(?:HAD|QUR)[0-9]*\b@?`)
	}
	if spec.OpenITIProfile == "preserve-inline-bars" || extended {
		unsupportedInline = "@~"
	}
	finishParagraph := func() {
		if paragraph.text != "" {
			page = append(page, paragraph)
			paragraph = fragment{}
		}
	}
	finishPage := func(vol, tag string) error {
		finishParagraph()
		if !seenVolumes[vol] {
			h.Book.Volumes = append(h.Book.Volumes, vol)
			seenVolumes[vol] = true
		}
		for _, f := range page {
			basis := "section"
			if tag != "" {
				basis = "digital"
			}
			position++
			c := hadith.Component{Role: f.role, Text: f.text, Language: "ar", SourceID: source.ID, Permissions: copiedPermissions(source.Rights.Permissions)}
			if err := emit(hadith.Record{ID: f.id, Position: position, Chapter: f.section, Passages: []hadith.Component{c}, Location: &model.Location{Semantic: ranges[f.section], Volume: vol, Page: tag, Basis: basis, FirstLine: f.first, LastLine: f.last}}); err != nil {
				return err
			}
		}
		page = nil
		pendingBytes = 0
		return nil
	}
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		line++
		raw := scanner.Text()
		if unpagened && pages.MatchString(raw) {
			return fmt.Errorf("unpagened profile contains a page marker on line %d", line)
		}
		if !utf8.ValidString(raw) || strings.ContainsRune(raw, 0) {
			return fmt.Errorf("invalid OpenITI text on line %d", line)
		}
		signature := raw
		if extended {
			signature = strings.TrimPrefix(signature, "\ufeff")
		}
		if line == 1 && signature != "######OpenITI#" {
			return fmt.Errorf("missing OpenITI signature")
		}
		if !headerEnded {
			if metadata.Len()+len(raw) > 64<<10 {
				return fmt.Errorf("OpenITI header exceeds 64 KiB")
			}
			metadata.WriteString(raw)
			metadata.WriteByte('\n')
			headerEnded = raw == "#META#Header#End#"
			continue
		}
		if strings.TrimSpace(raw) == "" {
			continue
		}
		prefix, role, body := false, "body", raw
		switch {
		case expanded && raw == "#####ENDNOTES#":
			finishParagraph()
			endnotes = true
			continue
		case expanded && strings.HasPrefix(raw, "### $ "):
			prefix, body = true, strings.TrimPrefix(raw, "### $ ")
		case expanded && strings.HasPrefix(raw, "#. "):
			// Retain this irregular source prefix literally rather than guessing punctuation.
			prefix, body = true, raw
		case raw == "### |EDITOR|":
			finishParagraph()
			editorial = true
			continue
		case headings.MatchString(raw):
			if unpagened {
				if err := finishPage(volume, ""); err != nil {
					return err
				}
			}
			match := headings.FindStringSubmatch(raw)
			depth := len(match[1])
			if (!expanded && depth > len(sections)+1) || depth > 16 || len(h.Sections) >= 5000 {
				return fmt.Errorf("invalid OpenITI heading depth on line %d", line)
			}
			finishParagraph()
			editorial = false
			if expanded && depth > len(sections)+1 {
				// A skipped source heading level attaches to the nearest actual ancestor.
				// No synthetic heading or religious text is introduced.
				depth = len(sections) + 1
			}
			sections = sections[:depth-1]
			var parent string
			if len(sections) > 0 {
				parent = sections[len(sections)-1]
			}
			section = fmt.Sprintf("section-%d", line)
			sections = append(sections, section)
			title := strings.TrimSpace(tags.ReplaceAllString(pages.ReplaceAllString(match[2], ""), ""))
			h.Sections = append(h.Sections, hadith.Section{ID: section, Kind: "section", Parent: parent, Arabic: title, Position: len(h.Sections) + 1})
			if unpagened {
				ranges[section] = sourceVerseRange(title, spec.CorpusURI, line)
			}
			prefix, role, body = true, "heading", match[2]
		case raw == "#":
			finishParagraph()
			continue
		case strings.HasPrefix(raw, "# "):
			prefix, body = true, raw[2:]
		case expanded && strings.HasPrefix(raw, "#") && !strings.HasPrefix(raw, "##"):
			prefix, body = true, strings.TrimPrefix(raw, "#")
		case strings.HasPrefix(raw, "~~"):
			body = raw[2:]
		case pages.MatchString(raw) && strings.TrimSpace(pages.ReplaceAllString(raw, "")) == "":
		default:
			if !extended || strings.HasPrefix(raw, "#") {
				return fmt.Errorf("unsupported OpenITI structure on line %d", line)
			}
			prefix = true
		}
		if endnotes && role == "body" {
			role = "note"
		}
		if editorial && role == "body" {
			role = "editorial"
		}
		if prefix {
			finishParagraph()
		}
		start, piece := 0, 0
		appendText := func(part string) error {
			if extended {
				part = strings.ReplaceAll(part, "%~%", "\n")
			}
			part = strings.TrimSpace(tags.ReplaceAllString(part, ""))
			if part == "" {
				return nil
			}
			if strings.ContainsAny(part, unsupportedInline) || strings.Contains(part, "PageV") || strings.Contains(part, "%~%") {
				return fmt.Errorf("unsupported inline annotation on line %d", line)
			}
			pendingBytes += len(part) + 1
			if pendingBytes > 512<<10 || len(paragraph.text)+len(part)+1 > 256<<10 {
				return fmt.Errorf("OpenITI page or paragraph exceeds bound")
			}
			if paragraph.text == "" {
				paragraph = fragment{id: fmt.Sprintf("line-%d-%d", line, piece), section: section, role: role, first: line, text: part}
			} else {
				paragraph.text += " " + part
			}
			paragraph.last = line
			return nil
		}
		for _, m := range pages.FindAllStringSubmatchIndex(body, -1) {
			if err := appendText(body[start:m[0]]); err != nil {
				return err
			}
			volume = body[m[2]:m[3]]
			tag := body[m[0]:m[1]]
			if err := finishPage(volume, tag); err != nil {
				return err
			}
			start = m[1]
			piece++
		}
		if err := appendText(body[start:]); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if !headerEnded {
		return fmt.Errorf("truncated OpenITI header")
	}
	finishParagraph()
	if len(page) > 0 {
		if err := finishPage(volume, ""); err != nil {
			return err
		}
	}
	h.Book.OriginalHeader = metadata.String()
	return head(h)
}

var explicitVerse = regexp.MustCompile(`^\[([0-9]{1,3})\.([0-9]{1,3})(?:-([0-9]{1,3}))?\]$`)

// sourceVerseRange accepts only an explicit valid surah.ayah[-ayah] heading.
// Unrecognized and invalid headings remain readable without an asserted mapping.
func sourceVerseRange(title, uri string, line int) *model.SemanticLocator {
	m := explicitVerse.FindStringSubmatch(title)
	if m == nil {
		return nil
	}
	surah, _ := strconv.Atoi(m[1])
	first, _ := strconv.Atoi(m[2])
	last := first
	if m[3] != "" {
		last, _ = strconv.Atoi(m[3])
	}
	locator := fmt.Sprintf("%d:%d", surah, first)
	if last != first {
		locator += fmt.Sprintf("-%d", last)
	}
	loc := &model.SemanticLocator{Kind: "tafsir", Locator: locator, FirstSurah: surah, FirstAyah: first, LastSurah: surah, LastAyah: last, Evidence: fmt.Sprintf("Explicit source heading %s at artifact line %d, %s. Original section membership; no inferred cross-edition alignment.", title, line, uri)}
	if loc.Validate() != nil {
		return nil
	}
	return loc
}
