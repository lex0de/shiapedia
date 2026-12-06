// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/catalog/acquisition.go

package catalog

import "strings"

// QualifiedArtifactURL allows individually pinned provider files, never an API,
// arbitrary URL, crawler or unqualified provider-wide acquisition grant.
func (s Source) QualifiedArtifactURL() (string, bool) {
	if location, ok := s.OpenITIArtifactURL(); ok {
		return location, true
	}
	if !s.Acquisition.Network || s.Acquisition.Method != "qualified-public-file" || s.Acquisition.URL == nil {
		return "", false
	}
	location := *s.Acquisition.URL
	if s.Provider == "Oxford Research Archive / Brill" && s.Book != nil && s.Book.Format == "original-pdf" && s.URL == "https://ora.ox.ac.uk/objects/uuid:8a5a1763-7371-4feb-a65c-b4227f6a45f0" && location == "https://ora.ox.ac.uk/objects/uuid%3A8a5a1763-7371-4feb-a65c-b4227f6a45f0/files/s9c67wq08h" {
		return location, true
	}
	if s.Provider == "Stichting Thaqalayn" && s.Tradition == "imami" && location == s.URL {
		if s.Hadith != nil && s.Hadith.Format == "thaqalayn-chapter-html" && location == "https://thaqalayn.com/chapter/1/1/0" {
			return location, true
		}
		if s.Book != nil && s.Book.Format == "thaqalayn-devotion-html" && strings.HasPrefix(location, "https://thaqalayn.com/duas/") && ValidID(strings.TrimPrefix(location, "https://thaqalayn.com/duas/")) {
			return location, true
		}
	}
	return "", false
}
