// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/catalog/document.go

package catalog

// Document is a currently readable immutable version with actual locators.
type Document struct {
	ID, Version, Title, Work, EditionID, Edition, EditionLanguage, EditionStatement        string
	SourceID, Locator, SourceURL, Author, Translator, Original, Language, CitationID       string
	Synthetic                                                                              bool
	Passages                                                                               []Passage
	CanExport                                                                              bool
	MatchType, Field, Kind, WorkID, CollectionID, Institutions, Classifications, AuthorIDs string
	GradingFacets                                                                          string
	MatchTier                                                                              int
	GradeSummary                                                                           string
	Notice, FrontMatter, UpstreamVersion                                                   string
	QuranPath                                                                              string
	HadithPath                                                                             string
}

// Passage is one unchanged source field, with its original order and role.
type Passage struct{ Original, Language, Role string }

// Page has stable identity ordering, a bounded page size and a generation cursor.
type Page struct {
	Documents    []Document
	Next         string
	Generation   int64
	LimitReached bool
}

// Excerpt returns a contiguous prefix of original text, never normalized text.
func (d Document) Excerpt() string {
	runes := []rune(d.Original)
	if len(runes) > 220 {
		return string(runes[:220]) + "…"
	}
	return d.Original
}
