// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/store.go

// Package store owns SQLite connections and stopped-service maintenance locks.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"syscall"
	"time"

	_ "modernc.org/sqlite"
)

// ErrIntegrity identifies incompatible schemas, provenance or persisted content.
var ErrIntegrity = errors.New("library integrity check failed")

// Store holds a shared lifetime reader lock or exclusive maintenance lock.
type Store struct {
	db             *sql.DB
	root           *os.Root
	lock           *os.File
	dir            string
	write          bool
	ledger         *ledgerHandle
	rankingCache   rankedCache
	evidenceCache  availabilityCache[EvidenceCoverage]
	catalogueCache availabilityCache[catalogueReadability]
}

// Open never creates or migrates a database unless create is explicit.
func Open(ctx context.Context, dir string, write, create bool) (*Store, error) {
	return openStore(ctx, dir, write, create, false)
}

// OpenForOperations takes the exclusive lock while allowing pending withdrawal recovery.
func OpenForOperations(ctx context.Context, dir string) (*Store, error) {
	return openStore(ctx, dir, true, false, true)
}

func openStore(ctx context.Context, dir string, write, create, recovery bool) (*Store, error) {
	if create && !write {
		return nil, fmt.Errorf("creation requires maintenance mode")
	}
	if create {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, err
		}
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("data directory must be a private real directory (0700)")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	s := &Store{root: root, dir: dir, write: write}
	fail := func(err error) (*Store, error) { return nil, errors.Join(err, s.Close()) }
	if err := rejectBackupRoot(root); err != nil {
		return fail(err)
	}
	s.lock, err = root.OpenFile("maintenance.lock", os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return fail(err)
	}
	info, err = s.lock.Stat()
	if err != nil {
		return fail(err)
	}
	if !privateSingleLink(info) {
		return fail(fmt.Errorf("maintenance lock must be private, regular and free of hard links"))
	}
	operation := syscall.LOCK_SH
	if write {
		operation = syscall.LOCK_EX
	}
	for {
		err = syscall.Flock(int(s.lock.Fd()), operation|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) {
			return fail(err)
		}
		timer := time.NewTimer(25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return fail(fmt.Errorf("maintenance lock: %w", ctx.Err()))
		case <-timer.C:
		}
	}
	for _, name := range []string{"library.sqlite", "library.sqlite-wal", "library.sqlite-shm"} {
		info, err := root.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fail(err)
		}
		if !privateSingleLink(info) {
			return fail(fmt.Errorf("database and sidecars must be private regular files without hard links"))
		}
	}
	if create {
		f, err := root.OpenFile("library.sqlite", os.O_CREATE|os.O_EXCL|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
		if err != nil && !errors.Is(err, os.ErrExist) {
			return fail(err)
		}
		if f != nil {
			if err := f.Close(); err != nil {
				return fail(err)
			}
		}
	}
	s.db, err = openDB(ctx, filepath.Join(dir, "library.sqlite"), write)
	if err != nil {
		return fail(err)
	}
	if !recovery {
		if err := s.bindExistingLedger(ctx); err != nil {
			return fail(err)
		}
	}
	return s, nil
}

func privateSingleLink(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Nlink == 1 && info.Mode().IsRegular() && info.Mode().Perm()&0077 == 0
}

func rejectBackupRoot(root *os.Root) error {
	for _, name := range []string{"checksums.sha256", "evidence/withdrawal-ledger.json"} {
		if _, err := root.Lstat(name); err == nil {
			return fmt.Errorf("%w: backup package is not an active library; use backup verify and restore", ErrIntegrity)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func openDB(ctx context.Context, path string, write bool) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: path}
	params := url.Values{"mode": {"rw"}}
	for _, pragma := range []string{"foreign_keys(1)", "busy_timeout(1000)", "synchronous(FULL)", "trusted_schema(0)"} {
		params.Add("_pragma", pragma)
	}
	if !write {
		params.Add("_pragma", "query_only(1)")
	}
	u.RawQuery = params.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	pool := 4
	if write {
		pool = 1
	}
	db.SetMaxOpenConns(pool)
	db.SetMaxIdleConns(pool)
	fail := func(err error) (*sql.DB, error) { return nil, errors.Join(err, db.Close()) }
	if err := db.PingContext(ctx); err != nil {
		return fail(err)
	}
	var mode string
	statement := "PRAGMA journal_mode"
	if write {
		statement = "PRAGMA journal_mode=WAL"
	}
	if err := db.QueryRowContext(ctx, statement).Scan(&mode); err != nil {
		return fail(err)
	}
	if mode != "wal" {
		return fail(fmt.Errorf("WAL required, got %s", mode))
	}
	return db, nil
}

// Close releases database handles before releasing the maintenance lock.
func (s *Store) Close() error {
	var errs []error
	if s.db != nil {
		errs = append(errs, s.db.Close())
		s.db = nil
	}
	if s.ledger != nil {
		errs = append(errs, s.ledger.close())
		s.ledger = nil
	}
	if s.lock != nil {
		errs = append(errs, s.lock.Close())
		s.lock = nil
	}
	if s.root != nil {
		errs = append(errs, s.root.Close())
		s.root = nil
	}
	return errors.Join(errs...)
}

// Ping checks database reachability without migrations or network access.
func (s *Store) Ping(ctx context.Context) error {
	if s.db == nil {
		return sql.ErrConnDone
	}
	return s.db.PingContext(ctx)
}
