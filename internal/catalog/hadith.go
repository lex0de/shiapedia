// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/catalog/hadith.go

package catalog

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// LocalSource pins a single independently qualified edition and its inventory.
// JSONL is an explicit local export contract, not a claim to a provider API.
type LocalSource struct {
	Document            *OriginalPublication `json:"original_document,omitempty"`
	WritingContributors []WritingContributor `json:"writing_contributors,omitempty"`
	AuthorID            string               `json:"author_id,omitempty"`
	ArabicTitle         string               `json:"arabic_title,omitempty"`
	Subject             string               `json:"subject,omitempty"`
	WorkLinks           []BookLink           `json:"work_links,omitempty"`
	CorpusURI           string               `json:"corpus_uri,omitempty"`
	OpenITIProfile      string               `json:"openiti_profile,omitempty"`
	Volumes             int                  `json:"expected_volumes,omitempty"`
	Editor              string               `json:"editor,omitempty"`
	Publication         string               `json:"publication_date,omitempty"`
	CollectionID        string               `json:"collection_id"`
	EditionID           string               `json:"edition_id"`
	Language            string               `json:"language"`
	Version             string               `json:"version"`
	Format              string               `json:"format"`
	SHA256              string               `json:"sha256"`
	Bytes               int64                `json:"bytes"`
	MaxBytes            int64                `json:"max_bytes"`
	ExpectedRecords     int                  `json:"expected_records"`
	InventorySHA256     string               `json:"inventory_sha256"`
	Transliterator      string               `json:"transliteration_credit,omitempty"`
	ChapterInventory    string               `json:"chapter_inventory_sha256,omitempty"`
	ExpectedChapters    int                  `json:"expected_chapters,omitempty"`
	InventoryEvidence   string               `json:"inventory_evidence"`
	Conventions         string               `json:"conventions"`
	Notice              string               `json:"notice"`
	Qualified           bool                 `json:"acquisition_qualified"`
	Synthetic           bool                 `json:"synthetic,omitempty"`
	Coverage            string               `json:"coverage"`
}

// HadithSource retains the original API for hadith qualification callers.
type HadithSource = LocalSource

func validHash(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == 32 && s == strings.ToLower(s)
}

// LocalEdition returns the independently pinned local JSONL edition.
func (s Source) LocalEdition() *LocalSource {
	if s.Writing != nil {
		return s.Writing
	}
	if s.Book != nil {
		return s.Book
	}
	if s.Dua != nil {
		return s.Dua
	}
	return s.Hadith
}

// LocalParser identifies the typed schema used by the shared JSONL workflow.
func (s Source) LocalParser() string {
	if s.Writing != nil {
		return "writing-jsonl-v1"
	}
	if s.Book != nil {
		if s.Book.Format == "thaqalayn-devotion-html" {
			return "thaqalayn-devotion-v1"
		}
		if s.Book.Format == "original-pdf" {
			return "original-pdf-v1"
		}
		if s.Book.Format == "openiti-markdown" {
			if s.Book.OpenITIProfile == "imami-2026-v4" {
				return "openiti-v4"
			}
			if s.Book.OpenITIProfile == "imami-2026-v3" {
				return "openiti-v3"
			}
			if s.Book.OpenITIProfile == "imami-2026-v2" {
				return "openiti-v2"
			}
			return "openiti-v1"
		}
		return "book-jsonl-v1"
	}
	if s.Dua != nil {
		return "dua-jsonl-v1"
	}
	if s.Hadith != nil && s.Hadith.Format == "thaqalayn-volume-zip" {
		return "thaqalayn-volume-v1"
	}
	if s.Hadith != nil && s.Hadith.Format == "thaqalayn-chapter-html" {
		return "thaqalayn-html-v1"
	}
	return "hadith-jsonl-v1"
}
func (s Source) canStageLocal() bool {
	h := s.LocalEdition()
	return h != nil && h.Qualified && (s.Status == "conditional" || s.Status == "approved") && s.Rights.Permissions.Allows("fetch", "store") && ValidID(h.CollectionID) && ValidID(h.EditionID) && len(h.EditionID) <= 80 && h.Version != "" && validHash(h.SHA256) && validHash(h.InventorySHA256) && h.Bytes > 0 && h.Bytes <= h.MaxBytes && h.MaxBytes <= 256<<20 && h.ExpectedRecords > 0 && h.ExpectedRecords <= 100000 && (h.Format == "thaqalayn-volume-zip" && s.Hadith != nil || h.Format == "thaqalayn-devotion-html" && s.Book != nil && h.Language == "ar" || h.Format == "original-pdf" && s.Book != nil && h.Document != nil || h.Format == "thaqalayn-chapter-html" && s.Hadith != nil || h.Format == "salafipedia-"+s.LocalParser() || s.Book != nil && h.Format == "openiti-markdown" && h.Language == "ar" && h.CorpusURI != "") && (h.Language == "ar" || h.Language == "en" || h.Language == "fa" || s.Dua != nil && h.Language == "ar-Latn") && h.Conventions != "" && h.Notice != "" && h.InventoryEvidence != "" && (h.Coverage == "partial" || h.Coverage == "complete")
}
func (s Source) validateLocal() error {
	h := s.LocalEdition()
	if err := s.validateWriting(); err != nil {
		return err
	}
	if s.Book != nil {
		if err := s.validateBook(); err != nil {
			return err
		}
	}

	if s.Dua != nil && (s.Kind != "dua" || h.ExpectedChapters < 1 || h.ExpectedChapters > 5000 || !validHash(h.ChapterInventory) || h.Language == "en" && len(s.Translators) == 0 || h.Language == "ar-Latn" && strings.TrimSpace(h.Transliterator) == "") {
		return fmt.Errorf("unknown dua edition or missing contributor")
	}
	_, openITI := s.QualifiedArtifactURL()
	if h.Synthetic || !s.CanStage() || s.Acquisition.Network && !openITI || s.Acquisition.Hash == nil || *s.Acquisition.Hash != h.SHA256 || s.Acquisition.Parser == nil || *s.Acquisition.Parser != s.LocalParser() || len(s.Rights.Evidence) == 0 || len(s.Authors) == 0 {
		return fmt.Errorf("invalid local edition qualification: %s", s.ID)
	}
	foundLanguage := false
	for _, language := range s.Languages {
		foundLanguage = foundLanguage || language == h.Language
	}
	if !foundLanguage {
		return fmt.Errorf("edition language missing from source metadata")
	}
	for _, e := range s.Editions {
		if e.ID == h.EditionID && e.Language == h.Language && (h.Language != "en" || len(e.Translators) > 0 || s.Writing != nil) {
			return nil
		}
	}
	return fmt.Errorf("independent edition/contributor missing: %s", h.EditionID)
}

// ArtifactPins returns the shared acquisition bounds without changing corpus rules.
func (s Source) ArtifactPins() (hash string, bytes, limit int64) {
	if h := s.LocalEdition(); h != nil {
		return h.SHA256, h.Bytes, h.MaxBytes
	}
	if q := s.Quran; q != nil {
		return q.SHA256, q.Bytes, q.MaxBytes
	}
	return "", 0, 0
}

// Synthetic identifies development imports separately from production grants.
func (s Source) Synthetic() bool {
	return s.LocalEdition() != nil && s.LocalEdition().Synthetic || s.Quran != nil && s.Quran.Synthetic
}
