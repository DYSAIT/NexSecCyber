package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

func testServer(t *testing.T) (*server, string, string) {
	t.Helper()
	tmp := t.TempDir()
	workers := filepath.Join(tmp, "workers")
	proj := filepath.Join(workers, "example.test")
	if err := os.MkdirAll(filepath.Join(proj, "evidence", "manual"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, "findings.json"), []byte(`[
		{"title":"XSS refletido","severity":"high","cwe":"CWE-79","cvss":6.1,"description":"desc","evidence":["evidence/manual/poc.html"]}
	]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, "evidence", "manual", "poc.html"), []byte("<script>alert(1)</script>"), 0o644); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(tmp, "workers.db")
	web := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!doctype html><title>t</title>")}}
	return newServer(workers, db, web), workers, db
}

func req(t *testing.T, s *server, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Host = "127.0.0.1:8787"
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestStoreAndAPI(t *testing.T) {
	s, workers, db := testServer(t)
	stats, err := syncWorkers(workers, db)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Projects != 1 || stats.Findings != 1 || stats.Files != 2 {
		t.Fatalf("stats inesperados: %+v", stats)
	}

	w := req(t, s, http.MethodGet, "/api/data", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("data status %d", w.Code)
	}
	var data DataResponse
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Findings) != 1 || data.Findings[0].EvidenceCount != 1 {
		t.Fatalf("findings inesperados: %+v", data.Findings)
	}
	fid := data.Findings[0].ID
	if data.Files[0].Relpath != "evidence/manual/poc.html" && data.Files[1].Relpath != "evidence/manual/poc.html" {
		t.Fatalf("arquivo não sincronizado: %+v", data.Files)
	}

	w = req(t, s, http.MethodPost, "/api/findings/1/status", `{"status":"close","note":"corrigido"}`,
		map[string]string{"Content-Type": "application/json"})
	if w.Code != http.StatusOK {
		t.Fatalf("status update %d: %s", w.Code, w.Body.String())
	}
	w = req(t, s, http.MethodPost, "/api/findings/1/status", `{"status":"risk-acepto"}`,
		map[string]string{"Content-Type": "application/json"})
	if w.Code != http.StatusOK {
		t.Fatalf("status alias %d: %s", w.Code, w.Body.String())
	}
	// re-sync preserve status/history
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}
	w = req(t, s, http.MethodGet, "/api/data", "", nil)
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if data.Findings[0].Status != "risk-accepted" || len(data.History) != 2 {
		t.Fatalf("status/histórico: %+v", data.Findings[0])
	}
	hid := data.History[0].ID
	w = req(t, s, http.MethodPost, "/api/history/"+itoa(hid), `{"note":"editada"}`,
		map[string]string{"Content-Type": "application/json"})
	if w.Code != http.StatusOK {
		t.Fatalf("history edit %d: %s", w.Code, w.Body.String())
	}
	w = req(t, s, http.MethodDelete, "/api/history/"+itoa(hid), "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("history delete %d: %s", w.Code, w.Body.String())
	}
	_ = fid
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestSecurity(t *testing.T) {
	s, workers, db := testServer(t)
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}

	// Host não permitido
	r := httptest.NewRequest(http.MethodGet, "/api/data", nil)
	r.Host = "evil.example"
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("host evil: %d", w.Code)
	}

	// Origin não permitida em POST
	w = req(t, s, http.MethodPost, "/api/sync", `{}`, map[string]string{
		"Content-Type": "application/json",
		"Origin":       "http://evil.example",
	})
	if w.Code != http.StatusForbidden {
		t.Fatalf("origin evil: %d", w.Code)
	}

	// Content-Type exigido
	w = req(t, s, http.MethodPost, "/api/findings/1/status", `{"status":"closed"}`, map[string]string{"Content-Type": "text/plain"})
	if w.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("content-type: %d", w.Code)
	}

	// HTML servido como texto puro + CSP sandbox + nosniff
	w = req(t, s, http.MethodGet, "/file?project=example.test&path=evidence/manual/poc.html", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("file status %d: %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("content-type html: %q", ct)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("headers: %v", w.Header())
	}

	// Path traversal
	for _, p := range []string{"../other.test/findings.json", "../../etc/passwd", "..%2F..%2Fetc%2Fpasswd"} {
		w = req(t, s, http.MethodGet, "/file?project=example.test&path="+p, "", nil)
		if w.Code == http.StatusOK {
			t.Fatalf("traversal permitido: %s", p)
		}
	}

	// Index estático com CSP restritiva
	w = req(t, s, http.MethodGet, "/", "", nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'self'") {
		t.Fatalf("index: %d %v", w.Code, w.Header())
	}
}
