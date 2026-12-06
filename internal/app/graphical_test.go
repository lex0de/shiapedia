// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/graphical_test.go

package app

import (
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
)

func TestGraphicalAdministrationBoundaries(t *testing.T) {
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	a, err := newGraphicalAdmin(config.Config{DataDir: t.TempDir()}, r, "127.0.0.1:8091")
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, host, origin, body, session string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:50000"
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", origin)
		if session != "" {
			req.Header.Set("Cookie", "shiapedia-admin="+session)
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		return w
	}
	if w := request("GET", "/", "127.0.0.1:8091", "", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "Session secret") || strings.Contains(w.Body.String(), a.secret) {
		t.Fatal("unauthenticated view leaked a secret", w.Code)
	}
	if w := request("GET", "/", a.host, "", "", ""); w.Header().Get("Referrer-Policy") != "same-origin" {
		t.Fatal("native Firefox form Origin context must be preserved without cross-origin referrer disclosure")
	}
	for _, tc := range []struct{ host, origin, body string }{
		{"evil.example", "http://evil.example", "secret=" + a.secret},
		{a.host, "http://evil.example", "secret=" + a.secret},
		{a.host, "", "secret=" + a.secret},
		{a.host, "http://" + a.host, "secret=incorrect"},
		{a.host, "http://" + a.host, "secret=" + a.secret + "&secret=" + a.secret},
	} {
		if w := request("POST", "/login", tc.host, tc.origin, tc.body, ""); w.Code < 400 {
			t.Fatal("unsafe login accepted", tc, w.Code)
		}
	}
	w := request("POST", "/login", a.host, "http://"+a.host, url.Values{"secret": {a.secret}}.Encode(), "")
	if w.Code != 303 || !strings.Contains(w.Header().Get("Set-Cookie"), "HttpOnly") || !strings.Contains(w.Header().Get("Set-Cookie"), "SameSite=Strict") {
		t.Fatal("session cookie", w.Code, w.Header())
	}
	if w := request("POST", "/action", a.host, "http://"+a.host, "action=publish", a.session); w.Code != 403 {
		t.Fatal("CSRF bypass", w.Code)
	}
	if w := request("GET", "/action", a.host, "", "", a.session); w.Code != 405 {
		t.Fatal("GET mutation", w.Code)
	}
	if w := request("GET", "/private-artifact", a.host, "", "", a.session); w.Code != 404 {
		t.Fatal("unexpected route", w.Code)
	}
	for _, filter := range []string{"missing-persian", "structured-text"} {
		w := request("GET", "/?filter="+filter, a.host, "", "", a.session)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `value="`+filter+`"`) {
			t.Fatal("source acquisition filter unavailable", filter, w.Code)
		}
		_, inventory, _ := strings.Cut(w.Body.String(), "<h2>Sources, languages and acquisition</h2>")
		if !strings.Contains(inventory, `value="openiti-imami-al-kafi"`) || filter == "structured-text" && strings.Contains(inventory, `value="oxford-nahj-qutbuddin-2024"`) {
			t.Fatal("incorrect source acquisition inventory", filter)
		}
	}
}

func TestGraphicalRetainedArtifactRequiresValidation(t *testing.T) {
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	a, err := newGraphicalAdmin(config.Config{DataDir: dir}, r, "127.0.0.1:8091")
	if err != nil {
		t.Fatal(err)
	}
	source, err := sourceByID(r, "openiti-imami-al-kafi")
	if err != nil {
		t.Fatal(err)
	}
	hash, _, _ := source.ArtifactPins()
	path := filepath.Join(dir, "artifacts", "sha256", hash)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("SYNTHETIC unvalidated file; never source text"), 0600); err != nil {
		t.Fatal(err)
	}
	inspect := func() string {
		req := httptest.NewRequest("GET", "http://"+a.host+"/?filter=awaiting-validation", nil)
		req.RemoteAddr = "127.0.0.1:50000"
		req.Header.Set("Cookie", "shiapedia-admin="+a.session)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		return w.Body.String()
	}
	if body := inspect(); !strings.Contains(body, "Retained artifact path present; integrity and provenance must be validated") || strings.Contains(body, "SYNTHETIC unvalidated file") {
		t.Fatal("file presence must not grant admission or expose unvalidated bytes")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "outside"), path); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(inspect(), "Retained artifact path present; integrity and provenance must be validated") {
		t.Fatal("symlink treated as a retained artifact")
	}
}
