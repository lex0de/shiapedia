-- Shiapedia - Developed by lex0de (lex0de@tuta.com)
-- shiapedia/internal/store/migrations/011_release_lookup.sql

-- Avoid rebuilding an automatic index for each permission-aware release lookup.
CREATE INDEX document_version_release_edition ON document_versions(release_id,edition_id);
