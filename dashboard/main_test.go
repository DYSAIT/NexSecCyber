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
	return newServer(workers, db, web, newAuthManager("admin", "test-password")), workers, db
}

func login(t *testing.T, s *server) string {
	t.Helper()
	w := req(t, s, http.MethodPost, "/api/login", `{"username":"admin","password":"test-password"}`, map[string]string{"Content-Type": "application/json"})
	if w.Code != http.StatusOK {
		t.Fatalf("login status %d: %s", w.Code, w.Body.String())
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == sessionCookieName {
			if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
				t.Fatalf("cookie inseguro: %+v", c)
			}
			return c.Name + "=" + c.Value
		}
	}
	t.Fatal("cookie de sessão ausente")
	return ""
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

	cookie := login(t, s)
	auth := map[string]string{"Cookie": cookie}

	w := req(t, s, http.MethodGet, "/api/data", "", auth)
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
		map[string]string{"Content-Type": "application/json", "Cookie": cookie})
	if w.Code != http.StatusOK {
		t.Fatalf("status update %d: %s", w.Code, w.Body.String())
	}
	w = req(t, s, http.MethodPost, "/api/findings/1/status", `{"status":"risk-acepto"}`,
		map[string]string{"Content-Type": "application/json", "Cookie": cookie})
	if w.Code != http.StatusOK {
		t.Fatalf("status alias %d: %s", w.Code, w.Body.String())
	}
	// re-sync preserve status/history
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}
	w = req(t, s, http.MethodGet, "/api/data", "", auth)
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if data.Findings[0].Status != "risk-accepted" || len(data.History) != 2 {
		t.Fatalf("status/histórico: %+v", data.Findings[0])
	}
	hid := data.History[0].ID
	w = req(t, s, http.MethodPost, "/api/history/"+itoa(hid), `{"note":"editada"}`,
		map[string]string{"Content-Type": "application/json", "Cookie": cookie})
	if w.Code != http.StatusOK {
		t.Fatalf("history edit %d: %s", w.Code, w.Body.String())
	}
	w = req(t, s, http.MethodDelete, "/api/history/"+itoa(hid), "", auth)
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

	// API protegida sem sessão
	w = req(t, s, http.MethodGet, "/api/data", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("api sem sessão: %d", w.Code)
	}

	cookie := login(t, s)
	auth := map[string]string{"Cookie": cookie}

	// Content-Type exigido
	w = req(t, s, http.MethodPost, "/api/findings/1/status", `{"status":"closed"}`, map[string]string{"Content-Type": "text/plain", "Cookie": cookie})
	if w.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("content-type: %d", w.Code)
	}

	// HTML servido como texto puro + CSP sandbox + nosniff
	w = req(t, s, http.MethodGet, "/file?project=example.test&path=evidence/manual/poc.html", "", auth)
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
		w = req(t, s, http.MethodGet, "/file?project=example.test&path="+p, "", auth)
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

func TestAuth(t *testing.T) {
	s, workers, db := testServer(t)
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}
	jsonHeaders := map[string]string{"Content-Type": "application/json"}

	// Usuário errado
	w := req(t, s, http.MethodPost, "/api/login", `{"username":"root","password":"test-password"}`, jsonHeaders)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("usuário errado status %d", w.Code)
	}
	s.auth.clearFailures(clientIP(httptest.NewRequest(http.MethodPost, "/api/login", nil)))
	// Senha errada
	for i := 0; i < maxLoginFailures; i++ {
		w := req(t, s, http.MethodPost, "/api/login", `{"username":"admin","password":"errada"}`, jsonHeaders)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("senha errada status %d", w.Code)
		}
	}
	// Bloqueio após tentativas
	w = req(t, s, http.MethodPost, "/api/login", `{"username":"admin","password":"test-password"}`, jsonHeaders)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("lockout status %d", w.Code)
	}
	// Sessão válida, logout e invalidação
	s.auth.clearFailures(clientIP(httptest.NewRequest(http.MethodPost, "/api/login", nil)))
	cookie := login(t, s)
	w = req(t, s, http.MethodPost, "/api/logout", `{}`, map[string]string{"Content-Type": "application/json", "Cookie": cookie})
	if w.Code != http.StatusOK {
		t.Fatalf("logout status %d", w.Code)
	}
	w = req(t, s, http.MethodGet, "/api/data", "", map[string]string{"Cookie": cookie})
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("sessão pós-logout: %d", w.Code)
	}
}
