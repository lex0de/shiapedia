// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/catalog/manifest_test.go

package catalog

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/sources"
)

func TestRegistry(t *testing.T) {
	r, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if r.Revision != 13 || len(r.Sources) != 103 {
		t.Fatalf("unexpected revision %d with %d sources", r.Revision, len(r.Sources))
	}
	for _, s := range r.Sources {
		if s.Enabled {
			t.Fatal("production enabled")
		}
		public, err := json.Marshal(s.Public())
		if err != nil {
			t.Fatal(err)
		}
		for _, private := range []string{"evidence_urls", "permission_basis", "blockers", "artifact_sha256", "reviewer", "parser_version"} {
			if bytes.Contains(public, []byte(private)) {
				t.Fatal("private field", private)
			}
		}
	}
	for _, tc := range []struct{ name, old, new string }{
		{"schema", `"schema_version": 1`, `"schema_version": 2`},
		{"enabled", `"enabled": false`, `"enabled": true`},
		{"missing enabled", `"enabled": false,`, ``},
		{"null enabled", `"enabled": false`, `"enabled": null`},
		{"network", `"network_enabled": false`, `"network_enabled": true`},
		{"permission", `"index": "unknown"`, `"index": "yes"`},
		{"missing permission", `"fetch": "allow",`, ``},
		{"status", `"status": "conditional"`, `"status": "cleared"`},
		{"duplicate key", `"schema_version": 1`, `"schema_version": 1, "schema_version": 1`},
		{"unknown field", `"schema_version": 1`, `"injected": true, "schema_version": 1`},
		{"unsafe URL", `https://tanzil.net/download/`, `javascript:alert(1)`},
		{"reserved identity", `tanzil-uthmani-hafs"`, `synthetic-open"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := strings.Replace(string(sources.Manifest()), tc.old, tc.new, 1)
			if b == string(sources.Manifest()) {
				t.Fatal("test mutation missing")
			}
			if _, err := Parse([]byte(b)); err == nil {
				t.Fatal("accepted invalid registry")
			}
		})
	}
	var raw map[string]any
	if err := json.Unmarshal(sources.Manifest(), &raw); err != nil {
		t.Fatal(err)
	}
	list := raw["sources"].([]any)
	list[1].(map[string]any)["source_id"] = list[0].(map[string]any)["source_id"]
	b, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(b); err == nil {
		t.Fatal("duplicate source")
	}
}

func TestSafeURL(t *testing.T) {
	for _, tc := range []struct {
		url  string
		want bool
	}{{"https://example.org/book", true}, {"javascript:alert(1)", false}, {"//example.org", false}, {"https://user:secret@example.org", false}, {"data:text/html,<script>", false}} {
		if SafeURL(tc.url) != tc.want {
			t.Error(tc.url)
		}
	}
}

func FuzzManifest(f *testing.F) {
	f.Add([]byte(`{"schema_version":1}`))
	f.Add([]byte(`{"x":1,"x":2}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) < 4096 {
			_, _ = Parse(b)
		}
	})
}

func TestExactUnicodeEscapes(t *testing.T) {
	for _, tc := range []struct {
		body  string
		valid bool
	}{
		{`"\ud800"`, false}, {`"\udfff"`, false}, {`"\ud800x"`, false}, {`"\ud83d\ude00"`, true}, {`"literal \\ud800"`, true}, {`{"a":1,"a":2}`, false},
	} {
		if err := ValidateJSON([]byte(tc.body)); (err == nil) != tc.valid {
			t.Errorf("%s: %v", tc.body, err)
		}
	}
}
