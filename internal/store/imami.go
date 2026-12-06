// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/imami.go

package store

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/dossiers"
)

//go:embed catalogue/imami.json
var imamiCatalogue []byte

//go:embed catalogue/imami-works.json
var imamiWorks []byte

func seedImami(ctx context.Context, tx *sql.Tx, registry *catalog.Registry) error {
	var people []Scholar
	if err := json.Unmarshal(imamiCatalogue, &people); err != nil {
		return err
	}
	for _, p := range people {
		id := "scholar-" + p.ID
		if _, err := tx.ExecContext(ctx, query("quran-agent"), id, p.Name, false); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO scholars(agent_id,metadata,status) VALUES(?,?,'candidate') ON CONFLICT DO NOTHING`, id, mustJSON(p)); err != nil {
			return err
		}
		for _, alias := range append([]string{p.Name, p.Arabic}, p.Aliases...) {
			if _, err := tx.ExecContext(ctx, `INSERT INTO agent_aliases VALUES(?,?) ON CONFLICT DO NOTHING`, id, alias); err != nil {
				return err
			}
		}
		for _, role := range p.Roles {
			if _, err := tx.ExecContext(ctx, `INSERT INTO person_roles VALUES(?,?,?,?) ON CONFLICT DO NOTHING`, id, role, p.ImamNumber, strings.Join(p.Sources, " ")); err != nil {
				return err
			}
		}
	}
	var works [][]string
	if err := json.Unmarshal(imamiWorks, &works); err != nil {
		return err
	}
	for _, w := range works {
		if _, err := tx.ExecContext(ctx, `INSERT INTO works VALUES(?,?,'book') ON CONFLICT DO NOTHING`, w[0], w[1]); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO book_titles VALUES(?,?,?,?) ON CONFLICT DO NOTHING`, w[0], w[2], w[4], "Owner-specified Twelver discovery queue; exact editions and attribution need independent qualification"); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO work_contributors VALUES(?,?,'author') ON CONFLICT DO NOTHING`, w[0], "scholar-"+w[3]); err != nil {
			return err
		}
	}
	for _, t := range dossiers.Topics() {
		if _, err := tx.ExecContext(ctx, `INSERT INTO writing_topics VALUES(?,?,?) ON CONFLICT DO NOTHING`, t.ID, t.Title, t.Arabic); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO editorial_policies VALUES(?,?,strftime('%Y-%m-%dT%H:%M:%SZ','now')) ON CONFLICT DO NOTHING`, catalog.EditorialPolicy,
		"Owner S2 authorization: exclusively Twelver local noncommercial library; source-faithful reference admission subject to independent rights and reproducible technical fidelity; no human scholarly authentication implied"); err != nil {
		return err
	}
	for _, source := range registry.Sources {
		if _, err := tx.ExecContext(ctx, `INSERT INTO editorial_sources VALUES(?,?,?,?) ON CONFLICT(source_id) DO UPDATE SET classification=excluded.classification,included=excluded.included,policy_id=excluded.policy_id`, source.ID, source.EditorialClass(), source.EditoriallyEligible(), catalog.EditorialPolicy); err != nil {
			return err
		}
		tradition := source.Tradition
		if tradition == "" {
			tradition = "comparative"
			if source.ID == "tanzil-uthmani-hafs" {
				tradition = "shared"
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO source_traditions VALUES(?,?,?) ON CONFLICT(source_id) DO UPDATE SET tradition=excluded.tradition,evidence=excluded.evidence`, source.ID, tradition, "Editorial library scope; independent of legal rights and exact source reviews"); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, query("quran-agent"), "sistani-office", "Office of Sayyid Ali al-Sistani", false); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO institutions VALUES('sistani-office','institution','مكتب السيد علي السيستاني','https://www.sistani.org/english/','https://www.sistani.org/english/') ON CONFLICT DO NOTHING`); err != nil {
		return err
	}
	links := [][]string{
		{"imami-thaqalayn", "thaqalayn-imami", "", "catalogue", "https://thaqalayn.com/", "en", "Official Imami hadith library catalogue; consult each independently attributed edition.", "hadith-sciences"},
		{"imami-sistani-laws", "sistani-official", "sistani-office", "book", "https://www.sistani.org/english/book/48/", "en", "Official office publication catalogue for the fourth English Islamic Laws edition; no local rulings stored.", "fiqh"},
		{"imami-sistani-west", "sistani-official", "sistani-office", "book", "https://www.sistani.org/english/book/46/", "en", "Official source for A Code of Practice for Muslims in the West; external consultation required.", "fiqh"},
		{"imami-sistani-ar", "sistani-official", "sistani-office", "catalogue", "https://www.sistani.org/arabic/", "ar", "Official Arabic office catalogue; source-specific rulings remain external.", "fiqh"},
		{"imami-sistani-fa", "sistani-official", "sistani-office", "catalogue", "https://www.sistani.org/persian/", "fa", "Official Persian office catalogue; no local full-text indexing claimed.", "fiqh"},
		{"imami-qarai-candidate", "qarai-quran", "", "catalogue", "https://al-islam.org/quran", "en", "Quran translation discovery lead; Qarai edition rights and exact export remain unresolved.", "tawhid"},
		{"imami-mizan-candidate", "al-mizan-imami", "scholar-tabatabai", "book", "https://al-islam.org/al-mizan-exegesis-quran-volume-1-sayyid-muhammad-husayn-tabatabai", "en", "Al-Mizan volume-one discovery record; translation and republication permissions require qualification.", "aqidah"},
	}
	for _, l := range links {
		if _, err := tx.ExecContext(ctx, `INSERT INTO external_resources SELECT ?,?,?,?,?,?,'',?,'2026-12-04',? WHERE EXISTS(SELECT 1 FROM sources WHERE id=?) ON CONFLICT DO NOTHING`, l[0], l[1], nullable(l[2]), l[3], l[4], l[5], l[6], l[7], l[1]); err != nil {
			return err
		}
	}
	return nil
}

// SourceTradition returns editorial scope without changing any rights decision.
func (s *Store) SourceTradition(ctx context.Context, source string) (string, error) {
	var tradition string
	err := s.db.QueryRowContext(ctx, `SELECT coalesce((SELECT tradition FROM source_traditions WHERE source_id=?),'shared')`, source).Scan(&tradition)
	return tradition, err
}

// LocatorCard identifies an admitted source unit without duplicating its text.
type LocatorCard struct{ Kind, Locator, Evidence, Classification, Occasions, Document, Version, Title, Edition, Language, Author, Work, Source string }

// LocatorFilter selects genuine edition-specific units with current rights.
type LocatorFilter struct {
	Kind, Locator, Edition, Work, Source, Author, Language, Occasion, After string
	Surah, Ayah                                                             int
}

// ScholarlyLocators enumerates only currently permitted versions, bounded to 40 units.
func (s *Store) ScholarlyLocators(ctx context.Context, f LocatorFilter) ([]LocatorCard, error) {
	// Keep source locators outside the rights view's nested loops so an exact
	// reference does not enumerate unrelated document versions first.
	rows, err := s.db.QueryContext(ctx, `SELECT l.kind,l.locator,l.evidence,l.classification,l.occasions,v.document_id,v.id,v.title,v.edition_title,v.edition_language,
	coalesce((SELECT group_concat(a.name,', ') FROM work_contributors wc JOIN agents a ON a.id=wc.agent_id WHERE wc.work_id=v.work_id AND wc.role='author'),''),v.work_id,v.source_id
	FROM scholarly_locators l CROSS JOIN readable_versions v ON v.id=l.version_id
	WHERE (?1='' OR l.kind=?1) AND (?2='' OR l.locator=?2) AND (?3='' OR v.edition_id=?3) AND v.document_id>?6
	AND (?4=0 OR (l.first_surah*1000+l.first_ayah<=?4*1000+?5 AND l.last_surah*1000+l.last_ayah>=?4*1000+?5))
	AND (?7='' OR v.work_id=?7) AND (?8='' OR v.source_id=?8)
 AND (?9='' OR EXISTS(SELECT 1 FROM work_contributors wc WHERE wc.work_id=v.work_id AND wc.agent_id=?9))
 AND (?10='' OR EXISTS(SELECT 1 FROM json_each(l.occasions) WHERE value=?10))
 AND (?11='' OR v.edition_language=?11)
 AND NOT EXISTS(SELECT 1 FROM source_traditions st WHERE st.source_id=v.source_id AND st.tradition='comparative')
 ORDER BY v.document_id LIMIT 40`, f.Kind, f.Locator, f.Edition, f.Surah, f.Ayah, f.After, f.Work, f.Source, f.Author, f.Occasion, f.Language)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LocatorCard
	for rows.Next() {
		var c LocatorCard
		if err := rows.Scan(&c.Kind, &c.Locator, &c.Evidence, &c.Classification, &c.Occasions, &c.Document, &c.Version, &c.Title, &c.Edition, &c.Language, &c.Author, &c.Work, &c.Source); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
