// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/tools/edition-inventory/main.go

// Command edition-inventory inspects an authorized local OpenITI artifact.
// It calculates proposed pins only; it grants no rights and records no approval.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"syscall"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/ingest/books"
	parser "github.com/lex0de/shiapedia/internal/ingest/hadith"
)

func main() {
	path := flag.String("file", "", "Authorized local original")
	spec := flag.String("specification", "", "JSON source proposal with documented acquisition and storage rights")
	manifest := flag.String("manifest", "", "Source registry, for --source")
	id := flag.String("source", "", "Exact registered source ID instead of --specification")
	flag.Parse()
	if *id != "" {
		if *spec != "" || *path == "" || flag.NArg() != 0 {
			fmt.Fprintln(os.Stderr, "choose --source with --file, or --specification with --file")
			os.Exit(1)
		}
		if err := inspectRegistered(*manifest, *id, *path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := inspect(*path, *spec); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func inspect(path, spec string) error {
	f, err := os.Open(spec)
	if err != nil {
		return err
	}
	defer f.Close()
	var s catalog.Source
	dec := json.NewDecoder(io.LimitReader(f, 256<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return err
	}
	if s.Book == nil || !s.Rights.Permissions.Allows("fetch", "store") || len(s.Rights.Evidence) == 0 {
		return fmt.Errorf("documented book acquisition and storage qualification required")
	}
	artifact, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer artifact.Close()
	info, err := artifact.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > 64<<20 {
		return fmt.Errorf("artifact must be a regular file within 64 MiB")
	}
	digest := sha256.New()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	r, err := books.Inventory(ctx, io.TeeReader(artifact, digest), s)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(struct {
		SHA256 string
		Bytes  int64
		Report books.Report
	}{fmt.Sprintf("%x", digest.Sum(nil)), info.Size(), r})
}

// inspectRegistered derives metadata only. It neither grants rights nor publishes content.
func inspectRegistered(manifest, id, path string) error {
	r, err := catalog.Load(manifest)
	if err != nil {
		return err
	}
	var source catalog.Source
	for _, s := range r.Sources {
		if s.ID == id {
			source = s
			break
		}
	}
	if source.LocalEdition() == nil || !source.Rights.Permissions.Allows("fetch", "store") || len(source.Rights.Evidence) == 0 {
		return fmt.Errorf("qualified registered local edition required")
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > source.LocalEdition().MaxBytes {
		return fmt.Errorf("original must be a bounded regular file")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var report any
	switch {
	case source.Book != nil:
		report, err = books.Inventory(ctx, f, source)
	case source.Hadith != nil && source.Hadith.Format == "thaqalayn-volume-zip":
		report, err = parser.Volume(ctx, f, source, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil })
	case source.Hadith != nil && source.Hadith.Format == "thaqalayn-chapter-html":
		report, err = parser.Chapter(ctx, f, source, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil })
	default:
		return fmt.Errorf("inventory adapter unavailable")
	}
	b, _ := json.Marshal(source)
	result := map[string]any{"report": report, "specification_sha256": ingest.Hash(b)}
	if err != nil {
		result["validation_error"] = err.Error()
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "\t")
	if e := enc.Encode(result); e != nil {
		return e
	}
	return err
}
