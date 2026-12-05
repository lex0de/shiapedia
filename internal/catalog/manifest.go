// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/catalog/manifest.go

// Package catalog validates source identities and exposes public metadata only.
package catalog

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lex0de/shiapedia/internal/rights"
	"github.com/lex0de/shiapedia/sources"
)

// Edition describes an independent, potentially unqualified edition.
type Edition struct {
	ID           string   `json:"edition_id"`
	Title        string   `json:"title"`
	Language     string   `json:"language"`
	Statement    *string  `json:"edition_statement"`
	Authors      []string `json:"authors"`
	Translators  []string `json:"translators"`
	Publisher    *string  `json:"publisher"`
	Numbering    *string  `json:"numbering_scheme"`
	Review       string   `json:"human_review_status"`
	Reading      string   `json:"reading,omitempty"`
	Upstream     string   `json:"upstream_edition,omitempty"`
	Relationship string   `json:"work_relationship,omitempty"`
	Contributors []struct {
		Name string `json:"name"`
		Role string `json:"role"`
	} `json:"contributors,omitempty"`
}

// RelationshipLabel names the edition's work-level relationship for readers.
func (e Edition) RelationshipLabel() string {
	return strings.ReplaceAll(e.Relationship, "-", " ")
}

// Source keeps private qualification evidence separate from its Public view.
type Source struct {
	Tradition   string        `json:"tradition,omitempty"`
	BookWork    string        `json:"book_work_id,omitempty"`
	BookWorks   []string      `json:"other_book_work_ids,omitempty"`
	Writing     *LocalSource  `json:"writing_ingestion,omitempty"`
	Book        *LocalSource  `json:"book_ingestion,omitempty"`
	Dua         *LocalSource  `json:"dua_ingestion,omitempty"`
	Quran       *QuranSource  `json:"quran_ingestion,omitempty"`
	Hadith      *HadithSource `json:"hadith_ingestion,omitempty"`
	ID          string        `json:"source_id"`
	Title       string        `json:"title"`
	Kind        string        `json:"kind"`
	Provider    string        `json:"provider"`
	Publisher   *string       `json:"original_publisher"`
	Authors     []string      `json:"authors"`
	Translators []string      `json:"translators"`
	Languages   []string      `json:"languages"`
	Formats     []string      `json:"formats"`
	URL         string        `json:"canonical_url"`
	Status      string        `json:"status"`
	Enabled     bool          `json:"enabled"`
	Upstream    struct {
		Version    *string `json:"version"`
		Commit     *string `json:"commit"`
		Kind       string  `json:"revision_kind"`
		LastUpdate *int64  `json:"last_update,omitempty"`
	} `json:"upstream"`
	Editions    []Edition `json:"editions"`
	Acquisition struct {
		Method     string  `json:"method"`
		Network    bool    `json:"network_enabled"`
		URL        *string `json:"artifact_url"`
		Hash       *string `json:"artifact_sha256"`
		Parser     *string `json:"parser_version"`
		Bytes      int64   `json:"artifact_bytes,omitempty"`
		AcquiredAt string  `json:"acquired_at,omitempty"`
	} `json:"acquisition"`
	Rights struct {
		License     *string            `json:"license"`
		Terms       *string            `json:"terms_url"`
		Evidence    []string           `json:"evidence_urls"`
		Permissions rights.Permissions `json:"permissions"`
		Conditions  []string           `json:"conditions"`
		Attribution *string            `json:"attribution"`
		Metadata    string             `json:"metadata_scope,omitempty"`
		Basis       *PermissionBasis   `json:"permission_basis,omitempty"`
	} `json:"rights"`
	Verification struct {
		Date     string  `json:"metadata_reviewed_at"`
		Body     bool    `json:"body_verified"`
		Owner    bool    `json:"owner_admitted"`
		Reviewer *string `json:"reviewer"`
	} `json:"verification"`
	Coverage struct {
		Target   *string `json:"target"`
		Expected *int    `json:"expected_records"`
		Claimed  *int    `json:"claimed_records"`
		Observed *int    `json:"observed_records"`
		Complete bool    `json:"complete"`
		Chapters *int    `json:"claimed_chapters,omitempty"`
	} `json:"coverage"`
	Blockers []string `json:"blockers"`
}

// PermissionBasis separates an operator's recorded scope from the holder's evidence.
type PermissionBasis struct {
	Holder      string `json:"holder"`
	Reference   string `json:"evidence_reference"`
	Scope       string `json:"operator_scope"`
	Recorded    string `json:"recorded_on"`
	Updates     string `json:"updates"`
	Withdrawals string `json:"withdrawals"`
}

// QuranSource qualifies acquisition and format; exact content review stays per run.
type QuranSource struct {
	EditionID       string `json:"edition_id"`
	Role            string `json:"role"`
	Format          string `json:"format"`
	Version         string `json:"version"`
	SHA256          string `json:"sha256"`
	Bytes           int64  `json:"bytes"`
	MaxBytes        int64  `json:"max_bytes"`
	URL             string `json:"url"`
	Qualified       bool   `json:"acquisition_qualified"`
	Synthetic       bool   `json:"synthetic,omitempty"`
	Conventions     string `json:"conventions"`
	Notice          string `json:"notice"`
	VerifiedAt      string `json:"verified_at"`
	AcquiredAt      string `json:"acquired_at"`
	Validation      string `json:"validation_status"`
	RequiresCurrent bool   `json:"requires_current"`
}

// CanStage separates verified acquisition/storage from editorial publication.
func (s Source) CanStage() bool {
	if s.LocalEdition() != nil {
		count := 0
		for _, spec := range []*LocalSource{s.Book, s.Dua, s.Hadith, s.Writing} {
			if spec != nil {
				count++
			}
		}
		return s.Quran == nil && count == 1 && s.canStageLocal()
	}
	q := s.Quran
	return q != nil && q.Qualified && s.Status != "rejected" && s.Status != "link-only" && s.Rights.Permissions.Allows("fetch", "store") && ValidID(q.EditionID) && len(q.EditionID) <= 108 && q.Version != "" && len(q.SHA256) == 64 && q.Bytes > 0 && q.MaxBytes >= q.Bytes && q.MaxBytes <= 16<<20 && q.Conventions != "" && q.Notice != ""
}

// Registry is an immutable startup snapshot; no network acquisition occurs.
type Registry struct {
	Schema   int    `json:"schema_version"`
	Revision int    `json:"registry_revision"`
	Reviewed string `json:"reviewed_at"`
	Use      string `json:"project_use"`
	Scope    string `json:"scope"`
	Policy   struct {
		Unknown  string   `json:"unknown_permissions"`
		Body     bool     `json:"body_ingestion_enabled"`
		Network  bool     `json:"network_acquisition_enabled"`
		Hadith   string   `json:"hadith_identity_policy"`
		Grades   string   `json:"grade_assertion_policy"`
		Requires []string `json:"admission_requires"`
		License  string   `json:"application_code_license"`
	} `json:"default_policy"`
	Sources []Source `json:"sources"`
	Hash    string   `json:"-"`
	raw     []byte
}

var identity = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,159}$`)

// ValidID excludes path separators and ambiguous URL syntax.
func ValidID(s string) bool { return identity.MatchString(s) }

// SafeURL permits credential-free HTTPS public links without query credentials.
func SafeURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(raw, "\r\n")
}

// Load reads a bounded local manifest, or the embedded registry for an empty path.
func Load(path string) (*Registry, error) {
	b := sources.Manifest()
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		b, err = io.ReadAll(io.LimitReader(f, 2<<20+1))
		closeErr := f.Close()
		if err != nil {
			return nil, err
		}
		if closeErr != nil {
			return nil, closeErr
		}
	}
	return Parse(b)
}

// Parse validates the complete version-one schema. M1b admits no real bodies.
func Parse(b []byte) (*Registry, error) {
	if len(b) > 2<<20 || !utf8.Valid(b) {
		return nil, fmt.Errorf("manifest size or UTF-8 invalid")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	if err := uniqueJSON(d, 0); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing manifest data")
	}
	d = json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var r Registry
	if err := d.Decode(&r); err != nil {
		return nil, fmt.Errorf("manifest schema: %w", err)
	}
	if err := requiredFields(b, "schema_version", "registry_revision", "reviewed_at", "project_use", "scope", "default_policy", "sources"); err != nil {
		return nil, err
	}
	var raw struct {
		Sources []json.RawMessage `json:"sources"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	for _, item := range raw.Sources {
		if err := requiredFields(item, "source_id", "title", "kind", "provider", "original_publisher", "authors", "translators", "languages", "formats", "canonical_url", "status", "enabled", "upstream", "editions", "acquisition", "rights", "verification", "coverage", "blockers"); err != nil {
			return nil, err
		}
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(item, &nested); err != nil {
			return nil, err
		}
		for _, part := range []struct {
			name string
			keys []string
		}{
			{"upstream", []string{"version", "commit", "revision_kind"}},
			{"acquisition", []string{"method", "network_enabled", "artifact_url", "artifact_sha256", "parser_version"}},
			{"rights", []string{"license", "terms_url", "evidence_urls", "permissions", "conditions", "attribution"}},
			{"verification", []string{"metadata_reviewed_at", "body_verified", "owner_admitted", "reviewer"}},
			{"coverage", []string{"target", "expected_records", "claimed_records", "observed_records", "complete"}},
		} {
			if err := requiredFields(nested[part.name], part.keys...); err != nil {
				return nil, err
			}
		}
	}
	if r.Schema != 1 || r.Revision < 1 || r.Use != "noncommercial" || r.Policy.Unknown != "deny" || r.Policy.Body || len(r.Sources) == 0 || len(r.Sources) > 1000 {
		return nil, fmt.Errorf("unsupported registry policy or version")
	}
	seen, editions := map[string]bool{}, map[string]bool{}
	for _, s := range r.Sources {
		if _, err := time.Parse("2006-01-02", s.Verification.Date); err != nil {
			return nil, fmt.Errorf("invalid source review date: %s", s.ID)
		}
		if !ValidID(s.ID) || strings.HasPrefix(s.ID, "synthetic-") || seen[s.ID] || s.Title == "" || s.Provider == "" || s.Kind == "" || !SafeURL(s.URL) {
			return nil, fmt.Errorf("invalid source identity: %s", s.ID)
		}
		if s.BookWork != "" && (s.Kind != "book" || !ValidID(s.BookWork) || s.Book != nil && s.BookWork != s.Book.CollectionID) {
			return nil, fmt.Errorf("invalid book work identity")
		}
		if len(s.BookWorks) > 0 {
			if s.Kind != "book" || s.BookWork == "" || s.Book != nil || len(s.BookWorks) > 20 {
				return nil, fmt.Errorf("additional works require an identified compilation")
			}
			works := map[string]bool{s.BookWork: true}
			for _, work := range s.BookWorks {
				if !ValidID(work) || works[work] {
					return nil, fmt.Errorf("invalid or duplicate compilation work")
				}
				works[work] = true
			}
		}
		seen[s.ID] = true
		switch s.Status {
		case "approved", "conditional", "unknown", "link-only", "rejected":
		default:
			return nil, fmt.Errorf("invalid source status: %s", s.ID)
		}
		// Enabling a future corpus needs its own reviewed importer/admission milestone.
		if s.Tradition != "" && s.Tradition != "shared" && s.Tradition != "imami" && s.Tradition != "comparative" {
			return nil, fmt.Errorf("invalid editorial tradition: %s", s.ID)
		}
		if s.Enabled || (s.Acquisition.Network && (!s.CanStage() || !r.Policy.Network)) {
			return nil, fmt.Errorf("manifest cannot directly admit production content: %s", s.ID)
		}
		if s.Acquisition.Bytes != 0 || s.Acquisition.AcquiredAt != "" {
			_, dateErr := time.Parse(time.RFC3339, s.Acquisition.AcquiredAt)
			if s.Acquisition.Bytes <= 0 || s.Acquisition.Hash == nil || !validHash(*s.Acquisition.Hash) || dateErr != nil || !s.Rights.Permissions.Allows("fetch", "store") {
				return nil, fmt.Errorf("invalid acquired artifact provenance: %s", s.ID)
			}
		}
		if s.Quran != nil {
			if s.Quran.Synthetic || !s.CanStage() || !SafeURL(s.Quran.URL) {
				return nil, fmt.Errorf("invalid Quran acquisition specification: %s", s.ID)
			}
			if _, err := hex.DecodeString(s.Quran.SHA256); err != nil {
				return nil, fmt.Errorf("invalid Quran artifact hash")
			}
			if _, err := time.Parse(time.RFC3339, s.Quran.VerifiedAt); err != nil {
				return nil, fmt.Errorf("invalid Quran version check date")
			}
			if _, err := time.Parse(time.RFC3339, s.Quran.AcquiredAt); err != nil {
				return nil, fmt.Errorf("invalid Quran acquisition date")
			}
			if s.Acquisition.Hash == nil || *s.Acquisition.Hash != s.Quran.SHA256 || s.Acquisition.URL == nil || *s.Acquisition.URL != s.Quran.URL || s.Acquisition.Parser == nil {
				return nil, fmt.Errorf("inconsistent Quran acquisition pins")
			}
			if s.Quran.Validation != "structurally-validated-awaiting-editorial-review" && s.Quran.Validation != "awaiting-validation" {
				return nil, fmt.Errorf("invalid Quran validation status")
			}
			switch s.ID {
			case "tanzil-qarai-en":
				if s.Tradition != "imami" || s.Quran.Format != "tanzil-translation-txt-v1" || s.Quran.Role != "translation" || s.QuranLanguage() != "en" || len(s.Translators) != 1 || s.Translators[0] != "Ali Quli Qarai" || *s.Acquisition.Parser != "quran-tanzil-translation-v1" {
					return nil, fmt.Errorf("invalid exact Tanzil Qarai contract")
				}
			case "tanzil-uthmani-hafs", "quranenc-hilali-khan", "tanzil-latin-transliteration", "understandquran-transliteration", "eliyasee-publisher-edition":
			default:
				if s.Quran.Format != "shiapedia-quran-jsonl-v1" || s.Quran.Role != "translation" || s.Acquisition.Network || s.Acquisition.Method != "pinned-local-file" || (s.QuranLanguage() != "en" && s.QuranLanguage() != "fa") || len(s.Translators) == 0 || len(s.Rights.Evidence) == 0 || *s.Acquisition.Parser != "quran-jsonl-v1" {
					return nil, fmt.Errorf("Quran source requires an independently qualified local translation contract: %s", s.ID)
				}
			}
			if s.Quran.Role != "arabic" && s.Quran.Role != "translation" && s.Quran.Role != "transliteration" {
				return nil, fmt.Errorf("invalid Quran role")
			}
			found := false
			for _, edition := range s.Editions {
				found = found || edition.ID == s.Quran.EditionID
			}
			if !found {
				return nil, fmt.Errorf("Quran edition identity missing")
			}
		}
		if s.LocalEdition() != nil {
			if err := s.validateLocal(); err != nil {
				return nil, err
			}
		}
		if err := s.Rights.Permissions.Validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", s.ID, err)
		}
		if p := s.Rights.Basis; p != nil {
			if _, err := time.Parse("2006-01-02", p.Recorded); err != nil || p.Holder == "" || p.Reference == "" || p.Scope == "" || p.Updates == "" || p.Withdrawals == "" {
				return nil, fmt.Errorf("incomplete permission evidence for %s", s.ID)
			}
		}
		for _, e := range s.Editions {
			if !ValidID(e.ID) || editions[e.ID] || e.Title == "" || e.Language == "" {
				return nil, fmt.Errorf("invalid or duplicate edition: %s", e.ID)
			}
			switch e.Relationship {
			case "", "original", "direct-translation", "abridged-translation", "commentary", "explanation", "adaptation", "extracts", "unverified":
			default:
				return nil, fmt.Errorf("unknown edition relationship: %s", e.ID)
			}
			editions[e.ID] = true
		}
		if s.ID == "islamqa-info-links" {
			if s.Status != "link-only" {
				return nil, fmt.Errorf("IslamQA must remain link-only")
			}
			for _, v := range s.Rights.Permissions {
				if v != "deny" {
					return nil, fmt.Errorf("IslamQA body permission must be denied")
				}
			}
		}
	}
	r.Hash = fmt.Sprintf("%x", sha256.Sum256(b))
	r.raw = append([]byte(nil), b...)
	return &r, nil
}

func requiredFields(b []byte, keys ...string) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(b, &object); err != nil {
		return err
	}
	for _, key := range keys {
		value, ok := object[key]
		if !ok {
			return fmt.Errorf("manifest missing required field: %s", key)
		}
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			switch key {
			case "original_publisher", "version", "commit", "artifact_url", "artifact_sha256", "parser_version", "license", "terms_url", "attribution", "reviewer", "target", "expected_records", "claimed_records", "observed_records":
			default:
				return fmt.Errorf("manifest field cannot be null: %s", key)
			}
		}
	}
	return nil
}

// ValidateJSON rejects duplicate keys, excessive nesting and trailing input.
func ValidateJSON(b []byte) error {
	// encoding/json replaces lone UTF-16 surrogate escapes. Reject them so an
	// importer cannot silently repair an original source string.
	for i := 0; i < len(b); i++ {
		if b[i] != '\\' {
			continue
		}
		i++
		if i >= len(b) || b[i] != 'u' {
			continue
		}
		if i+4 >= len(b) {
			return fmt.Errorf("incomplete Unicode escape")
		}
		v, err := strconv.ParseUint(string(b[i+1:i+5]), 16, 16)
		if err != nil {
			return err
		}
		i += 4
		if v >= 0xdc00 && v <= 0xdfff {
			return fmt.Errorf("unpaired Unicode surrogate")
		}
		if v >= 0xd800 && v <= 0xdbff {
			if i+6 >= len(b) || b[i+1] != '\\' || b[i+2] != 'u' {
				return fmt.Errorf("unpaired Unicode surrogate")
			}
			low, err := strconv.ParseUint(string(b[i+3:i+7]), 16, 16)
			if err != nil || low < 0xdc00 || low > 0xdfff {
				return fmt.Errorf("unpaired Unicode surrogate")
			}
			i += 6
		}
	}
	d := json.NewDecoder(bytes.NewReader(b))
	if err := uniqueJSON(d, 0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("trailing JSON data")
	}
	return nil
}

// Snapshot returns exact private registry bytes for provenance and backups.
func (r *Registry) Snapshot() []byte { return append([]byte(nil), r.raw...) }

// uniqueJSON rejects duplicate keys, excessive nesting and malformed containers.
func uniqueJSON(d *json.Decoder, depth int) error {
	if depth > 20 {
		return fmt.Errorf("manifest nesting exceeds limit")
	}
	t, err := d.Token()
	if err != nil {
		return err
	}
	if t == json.Delim('{') {
		seen := map[string]bool{}
		for d.More() {
			t, err := d.Token()
			if err != nil {
				return err
			}
			key, ok := t.(string)
			if !ok || seen[key] {
				return fmt.Errorf("duplicate or invalid JSON key")
			}
			seen[key] = true
			if err := uniqueJSON(d, depth+1); err != nil {
				return err
			}
		}
		_, err = d.Token()
		return err
	}
	if t == json.Delim('[') {
		for d.More() {
			if err := uniqueJSON(d, depth+1); err != nil {
				return err
			}
		}
		_, err = d.Token()
		return err
	}
	return nil
}

// PublicSource contains only owner-written catalogue fields, never raw evidence.
type PublicSource struct {
	Tradition                                                                                                   string
	ReadableRecords                                                                                             int
	ID, Title, Provider, Kind, URL, Status, Version, Attribution, Coverage, Availability, License, Verification string
	Languages                                                                                                   []string
	Editions                                                                                                    []Edition
	Permissions                                                                                                 rights.Permissions
}

// Public returns a deliberate whitelist for web/JSON output.
func (s Source) Public() PublicSource {
	p := PublicSource{Tradition: s.EditorialScope(), ID: s.ID, Title: s.Title, Provider: s.Provider, Kind: s.Kind, URL: s.URL, Status: s.Status, Languages: s.Languages, Editions: s.Editions, Permissions: s.Rights.Permissions, Availability: "Unavailable locally; not admitted"}
	if s.EditorialClass() == "general-provider" {
		p.Tradition = "general-provider"
	}
	p.Verification = fmt.Sprintf("Metadata reviewed %s; body verified: %t; owner admitted: %t", s.Verification.Date, s.Verification.Body, s.Verification.Owner)
	if s.Upstream.Version != nil {
		p.Version = *s.Upstream.Version
	} else if s.Upstream.Commit != nil {
		p.Version = *s.Upstream.Commit
	} else {
		p.Version = "Unversioned"
	}
	if s.Rights.Attribution != nil {
		p.Attribution = *s.Rights.Attribution
	}
	if s.Rights.License != nil {
		p.License = *s.Rights.License
	}
	if s.Coverage.Target != nil {
		p.Coverage = *s.Coverage.Target
	} else {
		p.Coverage = "Coverage unverified"
	}
	if s.Status == "link-only" {
		p.Availability = "External links only; no local full text"
	}
	return p
}

// QuranLanguage identifies the independent edition language without changing its text.
func (s Source) QuranLanguage() string {
	if s.Quran == nil {
		return ""
	}
	for _, e := range s.Editions {
		if e.ID == s.Quran.EditionID {
			return e.Language
		}
	}
	if s.Quran.Synthetic {
		return map[string]string{"arabic": "ar", "translation": "en", "transliteration": "ar-Latn"}[s.Quran.Role]
	}
	return ""
}

// EditorialScope is navigation metadata, never a legal permission decision.
func (s Source) EditorialScope() string {
	if s.Tradition != "" {
		return s.Tradition
	}
	if s.ID == "tanzil-uthmani-hafs" {
		return "shared"
	}
	if s.Synthetic() {
		return "development"
	}
	return "comparative"
}
