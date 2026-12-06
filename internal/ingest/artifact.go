// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/artifact.go

package ingest

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
)

// ErrPermission is an explicit denied/unknown acquisition or publication gate.
var ErrPermission = errors.New("source permission or admission blocked")

// ErrIntegrity identifies artifact/report/structure mismatches.
var ErrIntegrity = errors.New("import integrity failure")

// Artifact identifies private immutable content; Path is never a public URL.
type Artifact struct {
	SHA256 string
	Bytes  int64
	Path   string
}

// NewID generates an unguessable administrative run identifier without credentials.
func NewID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CheckSource requires an individually qualified edition and supported acquisition contract.
func CheckSource(s catalog.Source) error {
	if !s.EditoriallyEligible() {
		return fmt.Errorf("%w: source is editorially excluded or not classified for this Twelver library", ErrPermission)
	}
	if !s.CanStage() {
		return ErrPermission
	}
	if s.LocalEdition() != nil {
		if s.LocalEdition().Synthetic {
			if !strings.HasPrefix(s.ID, "synthetic-"+strings.TrimSuffix(s.LocalParser(), "-jsonl-v1")+"-") {
				return ErrPermission
			}
			return nil
		}
		_, openITI := s.QualifiedArtifactURL()
		if s.Acquisition.Network && !openITI || s.Acquisition.Parser == nil || *s.Acquisition.Parser != s.LocalParser() || len(s.Rights.Evidence) == 0 {
			return ErrPermission
		}
		return nil
	}
	q := s.Quran
	if _, err := hex.DecodeString(q.SHA256); err != nil {
		return fmt.Errorf("%w: invalid pinned artifact hash", ErrIntegrity)
	}
	if q.Synthetic {
		if !strings.HasPrefix(s.ID, "synthetic-quran-") {
			return ErrPermission
		}
		return nil
	}
	if q.Format != "shiapedia-quran-jsonl-v1" && q.Format != "tanzil-translation-txt-v1" && !regexp.MustCompile(`^[0-9]+\.[0-9]+(\.[0-9]+)?$`).MatchString(q.Version) {
		return fmt.Errorf("%w: invalid provider version", ErrIntegrity)
	}
	switch s.ID {
	case "tanzil-qarai-en":
		if q.Role != "translation" || q.Format != "tanzil-translation-txt-v1" || s.Tradition != "imami" || len(s.Translators) != 1 || s.Translators[0] != "Ali Quli Qarai" {
			return ErrPermission
		}
	case "tanzil-uthmani-hafs":
		if q.Role != "arabic" || q.Format != "tanzil-xml" {
			return ErrPermission
		}
	case "quranenc-hilali-khan":
		if q.Role != "translation" || q.Format != "quranenc-csv" || !q.RequiresCurrent {
			return ErrPermission
		}
	case "tanzil-latin-transliteration", "understandquran-transliteration", "eliyasee-publisher-edition":
		if q.Role != "transliteration" || q.Format != "tanzil-transliteration-txt" || len(s.Authors) == 0 {
			return ErrPermission
		}
	default:
		if q.Format != "shiapedia-quran-jsonl-v1" || q.Role != "translation" || s.Acquisition.Network || s.Acquisition.Method != "pinned-local-file" || len(s.Translators) == 0 || len(s.Rights.Evidence) == 0 {
			return ErrPermission
		}
	}
	return nil
}

// ProviderURL validates the entire acquisition location, not a hostname prefix.
func ProviderURL(s catalog.Source) (string, error) {
	if err := CheckSource(s); err != nil {
		return "", err
	}
	if s.LocalEdition() != nil {
		if location, ok := s.QualifiedArtifactURL(); ok && !s.Synthetic() {
			return location, nil
		}
		return "", ErrPermission
	}
	q := s.Quran
	if q.Synthetic || !s.Acquisition.Network {
		return "", ErrPermission
	}
	expected := ""
	switch s.ID {
	case "tanzil-qarai-en":
		expected = "https://tanzil.net/trans/?transID=en.qarai&type=txt-2"
	case "tanzil-uthmani-hafs":
		expected = "https://tanzil.net/pub/download/index.php?quranType=uthmani&outType=xml&marks=true&sajdah=true&tatweel=true&agree=true"
	case "quranenc-hilali-khan":
		expected = "https://quranenc.com/downloads/csv/english_hilali_khan_v" + q.Version + "-csv.1.csv"
	default:
		return "", ErrPermission
	}
	if q.URL != expected {
		return "", fmt.Errorf("%w: URL does not match the reviewed provider export", ErrPermission)
	}
	return expected, nil
}

// Client disables proxies/redirects and pins each connection to validated public IPs.
func Client(host string) *http.Client {
	transport := &http.Transport{Proxy: nil, DisableKeepAlives: true, ResponseHeaderTimeout: 15 * time.Second, MaxResponseHeaderBytes: 32 << 10}
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		name, port, err := net.SplitHostPort(address)
		if err != nil || name != host || port != "443" {
			return nil, ErrPermission
		}
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", name)
		if err != nil {
			return nil, err
		}
		if len(ips) == 0 {
			return nil, fmt.Errorf("provider has no IP addresses")
		}
		for _, ip := range ips {
			if !publicIP(ip) {
				return nil, fmt.Errorf("%w: nonpublic provider address", ErrPermission)
			}
		}
		var last error
		for _, ip := range ips {
			conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
			if err == nil {
				return conn, nil
			}
			last = err
		}
		return nil, last
	}
	return &http.Client{Transport: transport, Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error {
		return fmt.Errorf("%w: provider redirect rejected", ErrPermission)
	}}
}

func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	for _, cidr := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "2001:db8::/32"} {
		if netip.MustParsePrefix(cidr).Contains(ip) {
			return false
		}
	}
	return true
}

// Acquire reads only after affirmative fetch/storage checks, then verifies pins.
func Acquire(ctx context.Context, dataDir string, s catalog.Source, file string, network bool) (Artifact, error) {
	if err := CheckSource(s); err != nil {
		return Artifact{}, err
	}
	if (file == "") == !network {
		return Artifact{}, fmt.Errorf("choose exactly one local file or --network")
	}
	var reader io.ReadCloser
	if network {
		location, err := ProviderURL(s)
		if err != nil {
			return Artifact{}, err
		}
		// Reuse an unchanged retained original before making any outbound request.
		hash, bytes, _ := s.ArtifactPins()
		a := Artifact{SHA256: hash, Bytes: bytes, Path: "artifacts/sha256/" + hash}
		if err := VerifyArtifact(ctx, dataDir, a); err == nil {
			return a, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return Artifact{}, fmt.Errorf("retained original verification: %w", err)
		}
		u, _ := url.Parse(location)
		client := Client(u.Hostname())
		defer client.CloseIdleConnections()
		req, err := http.NewRequestWithContext(ctx, "GET", location, nil)
		if err != nil {
			return Artifact{}, err
		}
		req.Header.Set("User-Agent", "Shiapedia/0.2 source acquisition (lex0de@tuta.com)")
		response, err := client.Do(req)
		if err != nil {
			return Artifact{}, err
		}
		if response.StatusCode != 200 {
			return Artifact{}, errors.Join(fmt.Errorf("provider returned HTTP %d; no automatic retry", response.StatusCode), response.Body.Close())
		}
		reader = response.Body
	} else {
		f, err := os.OpenFile(file, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			return Artifact{}, err
		}
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() {
			return Artifact{}, errors.Join(fmt.Errorf("input must be a regular file"), err, f.Close())
		}
		reader = f
	}
	artifact, err := save(ctx, dataDir, s, reader)
	return artifact, errors.Join(err, reader.Close())
}

func save(ctx context.Context, dataDir string, s catalog.Source, r io.Reader) (Artifact, error) {
	root, err := os.OpenRoot(dataDir)
	if err != nil {
		return Artifact{}, err
	}
	defer root.Close()
	for _, dir := range []string{"staging", "artifacts/sha256"} {
		if err := root.MkdirAll(dir, 0700); err != nil {
			return Artifact{}, err
		}
	}
	id, err := NewID()
	if err != nil {
		return Artifact{}, err
	}
	temporary := "staging/" + id + ".partial"
	f, err := root.OpenFile(temporary, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return Artifact{}, err
	}
	defer root.Remove(temporary)
	h := sha256.New()
	expectedHash, expectedBytes, maxBytes := s.ArtifactPins()
	limited := io.LimitReader(&contextReader{ctx: ctx, r: r}, maxBytes+1)
	count, copyErr := io.Copy(io.MultiWriter(f, h), limited)
	if err := errors.Join(copyErr, f.Sync(), f.Close()); err != nil {
		return Artifact{}, err
	}
	hash := hex.EncodeToString(h.Sum(nil))
	if count != expectedBytes || hash != expectedHash || count > maxBytes {
		return Artifact{}, fmt.Errorf("%w: artifact bytes/hash differ from pinned edition (observed %d bytes, SHA-256 %s)", ErrIntegrity, count, hash)
	}
	path := "artifacts/sha256/" + hash
	if err := root.Link(temporary, path); err != nil && !errors.Is(err, os.ErrExist) {
		return Artifact{}, err
	}
	if err := VerifyArtifact(ctx, dataDir, Artifact{SHA256: hash, Bytes: count, Path: path}); err != nil {
		return Artifact{}, err
	}
	directory, err := root.Open("artifacts/sha256")
	if err != nil {
		return Artifact{}, err
	}
	if err := errors.Join(directory.Sync(), directory.Close()); err != nil {
		return Artifact{}, err
	}
	return Artifact{SHA256: hash, Bytes: count, Path: path}, nil
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r *contextReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(b)
}

// OpenArtifact resolves only the fixed hash-addressed private layout.
func OpenArtifact(dataDir string, a Artifact) (*os.File, error) {
	if len(a.SHA256) != 64 || a.Path != "artifacts/sha256/"+a.SHA256 {
		return nil, ErrIntegrity
	}
	if _, err := hex.DecodeString(a.SHA256); err != nil {
		return nil, ErrIntegrity
	}
	root, err := os.OpenRoot(dataDir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.OpenFile(a.Path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.Join(fmt.Errorf("artifact must be private and regular"), err, f.Close())
	}
	return f, nil
}

// VerifyArtifact re-reads the retained bytes before review and every promotion.
func VerifyArtifact(ctx context.Context, dataDir string, a Artifact) error {
	f, err := OpenArtifact(dataDir, a)
	if err != nil {
		return err
	}
	h := sha256.New()
	count, readErr := io.Copy(h, io.LimitReader(&contextReader{ctx: ctx, r: f}, a.Bytes+1))
	if err := errors.Join(readErr, f.Close()); err != nil {
		return err
	}
	if count != a.Bytes || hex.EncodeToString(h.Sum(nil)) != a.SHA256 {
		return fmt.Errorf("%w: retained artifact modified", ErrIntegrity)
	}
	return nil
}
