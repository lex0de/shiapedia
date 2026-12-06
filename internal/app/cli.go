// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/cli.go

// Package app composes the CLI, store and read-only web server.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/store"
	"github.com/lex0de/shiapedia/internal/web"
)

// Version identifies this milestone; release automation may set it with -ldflags.
var Version = "0.10.0-dev.s3"

const help = `Shiapedia - a local Islamic reference library

Usage: shiapedia [options] COMMAND [options]
  --help                         Show this help
  --version                      Show application version
  status | library status        Inspect the active library and its review queue
  library init                   Initialize an unused production path
  library import-artifact --from ARCHIVE --source ID
                                 Stage or reuse an exact retained artifact
  library transfer-review --from ARCHIVE --source ID
                                 Verify and reuse existing review evidence
  review                         Select an import and a review action
  review list | review show | review inspect | review approve | review approve-fidelity | review publish
                                 Select with --source ID or --run ID
  dossiers list | dossiers show --id SLUG [--revision N] | dossiers export --id SLUG
  dossiers template --id TEMPLATE | dossiers create --file PATH | dossiers revise --file PATH
  dossiers pick --record REF [--source ID] [--edition ID] [--json]
  dossiers add-evidence --id SLUG --record REF [--source ID] [--edition ID]
  dossiers validate | dossiers submit | dossiers review | dossiers publish | dossiers withdraw
                                 Select a dossier with --id SLUG
  sources status | sources pending | sources inspect --source ID
  sources manage                  Browse and manage source editions
  sources audit                   Inspect every active and historical source classification
  sources inventory [--corpus TYPE] [--author NAME] [--work ID] [--language CODE]
  sources propose [--output PATH]  Prepare a new private manifest proposal
  sources acquire --source IDS [--file PATH | --from DIR] [--dry-run] [--confirm IDS]
  sources acquire-eligible         Plan qualified artifacts [--language en] [--corpus devotional]
  sources missing-translations [--language en|ar|fa]
                                  Identify missing qualified counterpart editions
  sources references [--source ID] Assess source-faithful local-reference eligibility
  sources publish-references [--source ID] --confirm local-reference
                                  Publish individually eligible editions under S2 authorization
  sources review-batch [--source ID]
  sources publish-batch --source IDS [--confirm IDS]
  sources refresh --source ID --online
                                 Refresh a provider version explicitly
  admin --listen 127.0.0.1:8091  Start authenticated private graphical administration
  serve                          Start the read-only website
  migrate                        Initialize/update schema and registry explicitly
  sources list                   List public candidate metadata (offline)
  sources verify --source ID      Check candidate metadata and admission state
  verify                         Check schema, hashes, constraints and indexes
  import --source ID (--file PATH | --network) [--dry-run]
                                 Stage a pinned Quran, hadith, dua or book edition
  import list | import show --run ID | import report --run ID
  import revalidate --run ID      Check retained evidence without approval or rewrite
  import approve --run ID --report-sha256 HASH --reviewer NAME
         --attest-reviewed --authorize-publication
  import promote --run ID         Publish only an exact approved validation report
  dua resolve --record-version ID --ordinal N --locator REF --target-version ID
         --evidence TEXT --reviewer NAME --attest-reviewed
  scholars approve --id ID --reviewer NAME --attest-reviewed
  backup --output PATH [--label TEXT]
  backup inspect | backup verify --file PATH
  backup list [--ledger PATH]
  restore --file PATH --data-dir NEW_PATH --ledger PATH --head SHA256
  maintenance status | checkpoint | optimize | vacuum | ledger | recover | adopt
  sources withdraw | withdrawal-status | purge --source ID [--edition ID] [--release ID]
  sources withdrawals [--ledger PATH]
  releases list | show | rollback --edition ID [--release ID]
  index status | index verify | index rebuild
  sources check --source ID --online
                                 Explicit provider version check; never automatic
  dev fixtures --confirm-synthetic
                                 Publish invented data into an empty library
  dev writing-fixtures --confirm-synthetic
                                 Add invented catalogue maintenance records
  dev book-fixtures --confirm-synthetic
                                 Add invented multivolume reading cards
  dev dua-fixtures --confirm-synthetic
                                 Add invented Arabic, English and Latin reading cards
  dev hadith-fixtures --confirm-synthetic
                                 Add invented hadith-shaped development editions

Options: --data-dir PATH --manifest PATH --listen HOST:PORT --base-url ORIGIN
         --json --timeout DURATION --log-level debug|info|warn|error
         --read-timeout DURATION --write-timeout DURATION
Flags override SHIAPEDIA_ environment values and defaults.
Development fixtures require an explicit --data-dir; never loaded by serve.
`

type options struct {
	identity, edition                               string
	revision                                        int
	from, record                                    string
	position                                        int
	recordVersion, targetVersion, locator, evidence string
	ordinal                                         int
	command                                         string
	flags                                           map[string]string
	source                                          string
	confirm, help, version                          bool
	file, run, reportHash, reviewer                 string
	network, dryRun, attest, authorize, online      bool
	output, label, ledger, head                     string
	actor, reason, scopeKind, retention             string
	release, typed                                  string
	corpus, author, work, language                  string
}

func parse(args []string) (options, error) {
	var o options
	o.flags = map[string]string{}
	fs := flag.NewFlagSet("shiapedia", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	for _, name := range []string{"data-dir", "manifest", "listen", "base-url", "timeout", "log-level", "read-timeout", "write-timeout"} {
		fs.String(name, "", "")
	}
	fs.Bool("json", false, "")
	fs.StringVar(&o.identity, "id", "", "")
	fs.StringVar(&o.edition, "edition", "", "")
	fs.IntVar(&o.revision, "revision", 0, "")
	fs.StringVar(&o.from, "from", "", "")
	fs.StringVar(&o.record, "record", "", "")
	fs.IntVar(&o.position, "position", 1, "")
	fs.StringVar(&o.recordVersion, "record-version", "", "")
	fs.StringVar(&o.targetVersion, "target-version", "", "")
	fs.IntVar(&o.ordinal, "ordinal", -1, "")
	fs.StringVar(&o.locator, "locator", "", "")
	fs.StringVar(&o.evidence, "evidence", "", "")
	fs.StringVar(&o.source, "source", "", "")
	fs.BoolVar(&o.confirm, "confirm-synthetic", false, "")
	fs.BoolVar(&o.help, "help", false, "")
	fs.BoolVar(&o.version, "version", false, "")
	fs.StringVar(&o.file, "file", "", "")
	fs.StringVar(&o.run, "run", "", "")
	fs.StringVar(&o.reportHash, "report-sha256", "", "")
	fs.StringVar(&o.reviewer, "reviewer", "", "")
	fs.BoolVar(&o.network, "network", false, "")
	fs.BoolVar(&o.dryRun, "dry-run", false, "")
	fs.BoolVar(&o.attest, "attest-reviewed", false, "")
	fs.BoolVar(&o.authorize, "authorize-publication", false, "")
	fs.BoolVar(&o.online, "online", false, "")
	fs.StringVar(&o.output, "output", "", "")
	fs.StringVar(&o.label, "label", "", "")
	fs.StringVar(&o.ledger, "ledger", "", "")
	fs.StringVar(&o.head, "head", "", "")
	fs.StringVar(&o.actor, "actor", "", "")
	fs.StringVar(&o.reason, "reason", "", "")
	fs.StringVar(&o.scopeKind, "kind", "", "")
	fs.StringVar(&o.retention, "retention", "", "")
	fs.StringVar(&o.release, "release", "", "")
	fs.StringVar(&o.typed, "confirm", "", "")
	fs.StringVar(&o.corpus, "corpus", "", "")
	fs.StringVar(&o.author, "author", "", "")
	fs.StringVar(&o.work, "work", "", "")
	fs.StringVar(&o.language, "language", "", "")
	var flags, words []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") {
			words = append(words, arg)
			continue
		}
		flags = append(flags, arg)
		name := strings.TrimLeft(strings.SplitN(arg, "=", 2)[0], "-")
		if !strings.Contains(arg, "=") && name != "json" && name != "help" && name != "version" && name != "confirm-synthetic" && name != "network" && name != "dry-run" && name != "attest-reviewed" && name != "authorize-publication" && name != "online" {
			if i+1 >= len(args) {
				return o, fmt.Errorf("missing value for %s", arg)
			}
			i++
			flags = append(flags, args[i])
		}
	}
	if err := fs.Parse(flags); err != nil {
		return o, err
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "edition", "revision", "from", "record", "position", "id", "record-version", "target-version", "ordinal", "locator", "evidence", "source", "confirm-synthetic", "help", "version", "file", "run", "report-sha256", "reviewer", "network", "dry-run", "attest-reviewed", "authorize-publication", "online",
			"output", "label", "ledger", "head", "actor", "reason", "kind", "retention", "release", "confirm", "corpus", "author", "work", "language":
		default:
			o.flags[f.Name] = f.Value.String()
		}
	})
	o.command = strings.Join(words, " ")
	// Offline acquisition and maintenance need a separate budget from public
	// reader queries. Explicit operator deadlines always take precedence.
	if o.command != "serve" && o.flags["timeout"] == "" {
		o.flags["timeout"] = "5m"
	}
	if o.command == "sources refresh" {
		o.command = "sources check"
	}

	if o.help || o.version {
		return o, nil
	}
	if isSourceManager(o.command) {
		return o, validateSourceManagerOptions(o)
	}
	if o.corpus != "" || o.author != "" || o.work != "" || o.language != "" {
		return o, fmt.Errorf("coverage filters require sources inventory")
	}
	if isOperations(o.command) {
		return o, validateOperationsOptions(o)
	}
	if o.output != "" || o.label != "" || o.ledger != "" || o.head != "" || o.actor != "" || o.reason != "" ||
		o.scopeKind != "" || o.retention != "" || o.release != "" || o.typed != "" {
		return o, fmt.Errorf("operational flags require an applicable maintenance command")
	}
	if isDossierCommand(o.command) {
		return o, validateDossierOptions(o)
	}
	if o.edition != "" || o.revision != 0 {
		return o, fmt.Errorf("edition and revision options require a dossier command")
	}
	switch o.command {
	case "status", "library status", "library inspect", "library init", "library import-artifact", "library transfer-review", "review", "review list", "review show", "review inspect", "review approve", "review approve-fidelity", "review publish", "sources status", "sources pending", "sources inspect":
		return o, validateAdminOptions(o)
	case "scholars approve", "dua resolve", "admin", "serve", "migrate", "sources list", "sources verify", "verify", "dev fixtures", "dev hadith-fixtures", "dev dua-fixtures", "dev book-fixtures", "dev writing-fixtures", "import", "import list", "import show", "import report", "import revalidate", "import approve", "import promote", "sources check":
	default:
		return o, fmt.Errorf("choose an implemented command; see --help")
	}
	if o.from != "" || o.record != "" || o.position != 1 {
		return o, fmt.Errorf("archive and preview options require library or review commands")
	}
	if o.source != "" && o.command != "sources verify" && o.command != "sources check" && o.command != "import" {
		return o, fmt.Errorf("--source requires sources verify")
	}
	if o.command == "sources verify" && o.source == "" {
		return o, fmt.Errorf("--source is required")
	}
	if err := validateImportOptions(o); err != nil {
		return o, err
	}
	if o.confirm && o.command != "dev fixtures" && o.command != "dev hadith-fixtures" && o.command != "dev dua-fixtures" && o.command != "dev book-fixtures" && o.command != "dev writing-fixtures" {
		return o, fmt.Errorf("--confirm-synthetic requires dev fixtures")
	}
	if (o.command == "dev fixtures" || o.command == "dev hadith-fixtures" || o.command == "dev dua-fixtures" || o.command == "dev book-fixtures" || o.command == "dev writing-fixtures") && (o.flags["data-dir"] == "" || !o.confirm) {
		return o, fmt.Errorf("fixtures require explicit --data-dir and --confirm-synthetic")
	}
	return o, nil
}

// Run is testable without process exits or global flag/environment mutation.
func Run(ctx context.Context, args []string, out, errOut io.Writer, lookup func(string) (string, bool)) int {
	return run(ctx, args, strings.NewReader(""), out, errOut, lookup)
}

func run(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer, lookup func(string) (string, bool)) int {
	o, err := parse(args)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	if o.help {
		fmt.Fprint(out, help)
		return 0
	}
	if o.version {
		fmt.Fprintln(out, "shiapedia "+Version)
		return 0
	}
	cfg, err := config.Load(o.flags, lookup)
	if err != nil {
		return failure(errOut, o.flags["json"] == "true", 2, "configuration", err)
	}
	registry, err := catalog.Load(cfg.Manifest)
	if err != nil {
		return failure(errOut, cfg.JSON, 4, "manifest_invalid", err)
	}
	if o.command == "admin" {
		if err := runGraphical(ctx, cfg, registry, out); err != nil {
			return failure(errOut, cfg.JSON, 1, "admin", err)
		}
		return 0
	}
	if isSourceManager(o.command) {
		code, err := runSourceManager(ctx, o, cfg, registry, in, out)
		if err != nil {
			return operationFailure(errOut, cfg.JSON, err)
		}
		return code
	}
	if isOperations(o.command) {
		code, err := runOperations(ctx, o, cfg, registry, in, out)
		if err != nil {
			return operationFailure(errOut, cfg.JSON, err)
		}
		return code
	}
	if isDossierCommand(o.command) {
		code, err := runDossiers(ctx, o, cfg, registry, in, out)
		if err != nil {
			return operationFailure(errOut, cfg.JSON, err)
		}
		return code
	}
	if isAdmin(o.command) {
		code, err := runAdmin(ctx, o, cfg, registry, in, out)
		if err != nil {
			return operationFailure(errOut, cfg.JSON, err)
		}
		return code
	}
	if o.command == "sources list" {
		public, err := publicSources(ctx, cfg, registry)
		if err != nil {
			return operationFailure(errOut, cfg.JSON, err)
		}
		if cfg.JSON {
			return output(out, public)
		}
		for _, s := range public {
			if _, err := fmt.Fprintf(out, "%s\t%s\t%s\n", s.ID, s.Status, s.Availability); err != nil {
				return 1
			}
		}
		return 0
	}
	if o.command == "sources verify" {
		public, err := publicSources(ctx, cfg, registry)
		if err != nil {
			return operationFailure(errOut, cfg.JSON, err)
		}
		for _, s := range public {
			if s.ID == o.source {
				report := struct {
					Source                      catalog.PublicSource
					MetadataValid, BodyAdmitted bool
				}{s, true, s.ReadableRecords > 0}
				if cfg.JSON {
					if code := output(out, report); code != 0 {
						return code
					}
				} else {
					fmt.Fprintf(out, "%s: metadata valid; %d currently readable local records (%s). No network acquisition performed.\n", s.ID, s.ReadableRecords, s.Status)
				}
				if s.ReadableRecords > 0 {
					return 0
				}
				return 3
			}
		}
		return failure(errOut, cfg.JSON, 2, "unknown_source", fmt.Errorf("unknown source ID"))
	}
	opCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	s, err := store.Open(opCtx, cfg.DataDir, o.command != "serve", o.command == "migrate")
	if err == nil && (o.command == "serve" || o.command == "migrate") {
		err = s.RequireOperationalLineage(opCtx)
		if err != nil {
			err = errors.Join(err, s.Close())
		}
	}
	cancel()
	if err != nil {
		return operationFailure(errOut, cfg.JSON, err)
	}
	code := 0
	if o.command == "serve" {
		logger := slog.New(slog.NewTextHandler(errOut, &slog.HandlerOptions{Level: cfg.LogLevel}))
		err = web.Serve(ctx, cfg, s, registry, logger)
	} else {
		workCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
		switch o.command {
		case "migrate":
			err = s.Migrate(workCtx, registry, Version)
		case "verify":
			err = s.CheckRegistry(workCtx, registry)
			if err == nil {
				err = s.Verify(workCtx)
			}
		case "dev fixtures":
			err = s.CheckRegistry(workCtx, registry)
			if err == nil {
				err = s.SeedDevelopment(workCtx)
			}
		case "dev writing-fixtures":
			err = s.CheckRegistry(workCtx, registry)
			if err == nil {
				err = s.SeedWritingDevelopment(workCtx)
			}
		case "dev book-fixtures":
			err = s.CheckRegistry(workCtx, registry)
			if err == nil {
				err = s.SeedBookDevelopment(workCtx)
			}
		case "dev dua-fixtures":
			err = s.CheckRegistry(workCtx, registry)
			if err == nil {
				err = s.SeedDuaDevelopment(workCtx)
			}
		case "dev hadith-fixtures":
			err = s.CheckRegistry(workCtx, registry)
			if err == nil {
				err = s.SeedHadithDevelopment(workCtx)
			}
		default:
			err = s.CheckRegistry(workCtx, registry)
			if err == nil {
				code, err = runImportCommand(workCtx, o, cfg, s, registry, out)
			}
		}
		cancel()
		if err == nil && !isImportCommand(o.command) {
			if cfg.JSON {
				code = output(out, struct{ Command, Status string }{o.command, "ok"})
			} else {
				_, err = fmt.Fprintln(out, o.command+": ok")
			}
		}
	}
	err = errors.Join(err, s.Close())
	if err != nil {
		return operationFailure(errOut, cfg.JSON, err)
	}
	return code
}

func output(out io.Writer, value any) int {
	if json.NewEncoder(out).Encode(value) != nil {
		return 1
	}
	return 0
}
func failure(out io.Writer, jsonOutput bool, exit int, code string, err error) int {
	if jsonOutput {
		output(out, struct {
			Error string `json:"error"`
			Code  string `json:"code"`
			Exit  int    `json:"exit"`
		}{err.Error(), code, exit})
	} else {
		fmt.Fprintf(out, "%s: %v\n", code, err)
	}
	return exit
}
func operationFailure(out io.Writer, jsonOutput bool, err error) int {
	if errors.Is(err, context.Canceled) {
		return failure(out, jsonOutput, 130, "interrupted", err)
	}
	if errors.Is(err, ingest.ErrPermission) {
		return failure(out, jsonOutput, 3, "permission_blocked", err)
	}
	if errors.Is(err, store.ErrIntegrity) || errors.Is(err, ingest.ErrIntegrity) {
		return failure(out, jsonOutput, 4, "integrity", err)
	}
	return failure(out, jsonOutput, 1, "operation_failed", err)
}

// Main uses only the environment supplied by the invoking operator.
func Main(ctx context.Context, args []string) int {
	return run(ctx, args, os.Stdin, os.Stdout, os.Stderr, os.LookupEnv)
}
