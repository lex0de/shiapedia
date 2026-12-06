// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/catalog/publication.go

package catalog

import "fmt"

// OriginalPublication describes unchanged bytes, never a verified text extraction.
type OriginalPublication struct {
	Pages    int                `json:"file_pages"`
	Evidence string             `json:"inventory_evidence"`
	Entries  []PublicationEntry `json:"entries"`
}

// PublicationEntry is factual source-attested navigation within an exact PDF.
type PublicationEntry struct {
	ID       string `json:"id"`
	Kind     string `json:"kind,omitempty"`
	Number   string `json:"number,omitempty"`
	Page     int    `json:"file_page"`
	Evidence string `json:"evidence"`
}

// Validate bounds navigation without asserting printed pagination or authenticity.
func (d *OriginalPublication) Validate() error {
	if d.Pages < 1 || d.Pages > 20000 || d.Evidence == "" || len(d.Evidence) > 4096 || len(d.Entries) < 1 || len(d.Entries) > 2000 {
		return fmt.Errorf("invalid PDF inventory")
	}
	seen := map[string]bool{}
	for _, e := range d.Entries {
		if !ValidID(e.ID) || seen[e.ID] || e.Page < 1 || e.Page > d.Pages || e.Evidence == "" || len(e.Evidence) > 2048 {
			return fmt.Errorf("invalid PDF navigation")
		}
		if e.Kind != "" && (e.Kind != "sermon" && e.Kind != "letter" && e.Kind != "saying" || e.Number == "" || len(e.Number) > 64) {
			return fmt.Errorf("unsupported PDF locator")
		}
		seen[e.ID] = true
	}
	return nil
}
