// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/catalog/book.go

package catalog

import (
	"fmt"
	"regexp"
	"strings"
)

var openITICommit = regexp.MustCompile(`^[0-9a-f]{40}$`)
var openITIURI = regexp.MustCompile(`^([0-9]{4}[A-Za-z0-9]+)\.([A-Za-z0-9]+)\.([A-Za-z0-9]+-ara[1-9][0-9]*)$`)

// OpenITIArtifactURL validates an exact work file at an immutable OpenITI commit.
func (s Source) OpenITIArtifactURL() (string, bool) {
	if s.Provider != "OpenITI" || s.Book == nil || s.Book.Format != "openiti-markdown" ||
		!s.Acquisition.Network || s.Acquisition.Method != "openiti-pinned-file" || s.Acquisition.URL == nil ||
		s.Upstream.Kind != "git-commit" || s.Upstream.Commit == nil || !openITICommit.MatchString(*s.Upstream.Commit) ||
		s.Upstream.Version == nil || *s.Upstream.Version != s.Book.Version {
		return "", false
	}
	uri := openITIURI.FindStringSubmatch(s.Book.CorpusURI)
	if uri == nil {
		return "", false
	}
	path := *s.Upstream.Commit + "/data/" + uri[1] + "/" + uri[1] + "." + uri[2] + "/" + uri[0]
	location := "https://raw.githubusercontent.com/OpenITI/RELEASE/" + path
	for _, suffix := range []string{"", ".completed", ".mARkdown"} {
		if *s.Acquisition.URL == location+suffix && s.URL == "https://github.com/OpenITI/RELEASE/blob/"+path+suffix {
			return location + suffix, true
		}
	}
	return "", false
}

// BookLink documents a relationship at work level with exact source evidence.
type BookLink struct {
	Target   string `json:"target"`
	Kind     string `json:"kind"`
	Evidence string `json:"evidence"`
}

func (s Source) validateBook() error {
	b := s.Book
	if b.Document != nil {
		if b.Format != "original-pdf" || b.Document.Validate() != nil {
			return fmt.Errorf("invalid original publication")
		}
	} else if b.Format == "original-pdf" {
		return fmt.Errorf("missing original publication inventory")
	}
	if s.Kind != "book" || b.Volumes < 1 || b.Volumes > 500 || b.ExpectedChapters < 1 || b.ExpectedChapters > 5000 ||
		!validHash(b.ChapterInventory) || b.Language == "en" && len(s.Translators) == 0 || len(b.WorkLinks) > 32 {
		return fmt.Errorf("invalid book qualification")
	}
	if b.OpenITIProfile != "" && (b.Format != "openiti-markdown" || b.OpenITIProfile != "preserve-inline-bars" && b.OpenITIProfile != "imami-2026-v2" && b.OpenITIProfile != "imami-2026-v3" && b.OpenITIProfile != "imami-2026-v4") {
		return fmt.Errorf("unsupported OpenITI profile")
	}
	if b.AuthorID != "" && !ValidID(b.AuthorID) || b.Subject != "" && !ValidID(b.Subject) {
		return fmt.Errorf("invalid book catalogue identity")
	}
	for _, r := range b.WorkLinks {
		if !ValidID(r.Target) || r.Target == b.CollectionID || strings.TrimSpace(r.Evidence) == "" || len(r.Evidence) > 2048 {
			return fmt.Errorf("invalid book relationship")
		}
		switch r.Kind {
		case "commentary", "abridgement", "translation", "related":
		default:
			return fmt.Errorf("unknown book relationship")
		}
	}
	return nil
}
