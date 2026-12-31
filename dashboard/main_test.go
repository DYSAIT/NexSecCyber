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
	if len(data.Findings) != 1 || data.Findings[0].EvidenceCount != 1 || data.Findings[0].Number != 1 {
		t.Fatalf("findings inesperados: %+v", data.Findings)
	}
	w = req(t, s, http.MethodGet, "/api/findings/1", "", auth)
	if w.Code != http.StatusOK {
		t.Fatalf("busca por número %d: %s", w.Code, w.Body.String())
	}
	var byNumber Finding
	if err := json.Unmarshal(w.Body.Bytes(), &byNumber); err != nil || byNumber.Number != 1 || byNumber.Title == "" {
		t.Fatalf("achado por número inválido: %+v %v", byNumber, err)
	}
	w = req(t, s, http.MethodGet, "/api/findings/999", "", auth)
	if w.Code != http.StatusNotFound {
		t.Fatalf("número inexistente deveria dar 404: %d", w.Code)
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

func TestTargetsAPI(t *testing.T) {
	s, _, _ := testServer(t)
	s.targets = filepath.Join(t.TempDir(), "targets")
	cookie := login(t, s)
	auth := map[string]string{"Content-Type": "application/json", "Cookie": cookie}

	w := req(t, s, http.MethodPost, "/api/targets", `{"url":"not-a-url"}`, auth)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("url inválida aceita: %d", w.Code)
	}
	w = req(t, s, http.MethodPost, "/api/targets", `{"url":"https://a.example"}`, auth)
	if w.Code != http.StatusOK {
		t.Fatalf("add alvo %d: %s", w.Code, w.Body.String())
	}
	w = req(t, s, http.MethodPost, "/api/targets", `{"url":"https://b.example","activate":true}`, auth)
	if w.Code != http.StatusOK {
		t.Fatalf("add alvo b %d: %s", w.Code, w.Body.String())
	}
	w = req(t, s, http.MethodGet, "/api/targets", "", map[string]string{"Cookie": cookie})
	var state targetsState
	if err := json.Unmarshal(w.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if state.Active != "https://b.example" || len(state.Targets) != 2 {
		t.Fatalf("estado inesperado: %+v", state)
	}
	w = req(t, s, http.MethodPost, "/api/targets/active", `{"url":"https://a.example"}`, auth)
	if err := json.Unmarshal(w.Body.Bytes(), &state); err != nil || state.Active != "https://a.example" {
		t.Fatalf("ativar alvo: %d %+v %v", w.Code, state, err)
	}
	w = req(t, s, http.MethodPost, "/api/targets/active", `{"url":""}`, auth)
	if err := json.Unmarshal(w.Body.Bytes(), &state); err != nil || state.Active != "" {
		t.Fatalf("limpar alvo ativo: %d %+v %v", w.Code, state, err)
	}
	w = req(t, s, http.MethodPost, "/api/targets/remove", `{"url":"https://a.example"}`, auth)
	if err := json.Unmarshal(w.Body.Bytes(), &state); err != nil || len(state.Targets) != 1 || state.Active != "" {
		t.Fatalf("remover alvo: %d %+v %v", w.Code, state, err)
	}
}

func TestParsing(t *testing.T) {
	for label, want := range map[string]string{
		"Crítica": "critical", "Alta": "high", "Alto": "high", "Média": "medium", "Médio": "medium",
		"Baixa": "low", "Baixo": "low", "Informativa": "info", "High": "high",
	} {
		if got := mapSeverity(label); got != want {
			t.Errorf("mapSeverity(%q) = %q, quer %q", label, got, want)
		}
	}
	cvss := map[string]float64{
		"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H (9.8)": 9.8,
		"CVSS v3.1: 9.8":     9.8,
		"CVSS: 9.8":          9.8,
		"CVSS 9.8":           9.8,
		"CVSS 4.0 score 8.7": 8.7,
	}
	for text, want := range cvss {
		got := extractCVSS(text)
		if got == nil || *got != want {
			t.Errorf("extractCVSS(%q) = %v, quer %v", text, got, want)
		}
	}
	if got := extractCVSS("CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"); got != nil {
		t.Errorf("vetor sem score retornou %v", *got)
	}
}

func TestTemplatePlaceholderIgnored(t *testing.T) {
	md, err := os.ReadFile("../templates/projeto/RELATORIO.md")
	if err != nil {
		t.Fatal(err)
	}
	if items := parseFindingsMarkdown(string(md)); len(items) != 0 {
		t.Fatalf("template gerou achado falso: %+v", items)
	}
	md = []byte("## Achados\n### <Severidade> — <título do achado>\n\n### Alta — Real\nCWE-79 CVSS: 9.8\n")
	items := parseFindingsMarkdown(string(md))
	if len(items) != 1 || items[0].Title != "Real" || items[0].Severity != "high" {
		t.Fatalf("achados inesperados: %+v", items)
	}
}

func TestFindingsFallbackAndIsolation(t *testing.T) {
	root := t.TempDir()
	workers := filepath.Join(root, "workers")
	bad := filepath.Join(workers, "bad.test")
	good := filepath.Join(workers, "good.test")
	for _, dir := range []string{bad, good} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bad, "findings.json"), []byte(`[{`), 0o644); err != nil {
		t.Fatal(err)
	}
	// findings.json vazio deve cair no RELATORIO.md
	if err := os.WriteFile(filepath.Join(good, "findings.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(good, "RELATORIO.md"), []byte("## Achados\n### Alta — Falha X\nCVSS v3.1: 9.8\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(root, "workers.db")
	stats, err := syncWorkers(workers, db)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Projects != 1 || stats.Findings != 1 {
		t.Fatalf("projeto inválido derrubou os demais: %+v", stats)
	}
	data, err := loadData(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Findings) != 1 || data.Findings[0].Severity != "high" || data.Findings[0].CVSS == nil || *data.Findings[0].CVSS != 9.8 {
		t.Fatalf("fallback markdown falhou: %+v", data.Findings)
	}
}

func TestSyncPrunesRemovedProject(t *testing.T) {
	root := t.TempDir()
	workers := filepath.Join(root, "workers")
	proj := filepath.Join(workers, "sapien-local")
	if err := os.MkdirAll(filepath.Join(proj, "evidence", "manual"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, "findings.json"), []byte(`[{"title":"XSS","severity":"high"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(root, "workers.db")
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(proj); err != nil {
		t.Fatal(err)
	}
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}
	data, err := loadData(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Projects) != 0 || len(data.Findings) != 0 || len(data.Files) != 0 {
		t.Fatalf("projeto removido permaneceu: %+v %+v %+v", data.Projects, data.Findings, data.Files)
	}
}

func TestStableIDArchiveAndSymlink(t *testing.T) {
	root := t.TempDir()
	workers := filepath.Join(root, "workers")
	proj := filepath.Join(workers, "example.test")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(body string) {
		if err := os.WriteFile(filepath.Join(proj, "findings.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`[{"id":"xss-login","title":"XSS","severity":"high"}]`)
	db := filepath.Join(root, "workers.db")
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}
	data, err := loadData(db)
	if err != nil || len(data.Findings) != 1 {
		t.Fatalf("data inicial: %+v %v", data.Findings, err)
	}
	id := data.Findings[0].ID
	if _, err := setStatus(id, "closed", nil, db, false); err != nil {
		t.Fatal(err)
	}
	// mudar título mantendo o id preserva status e id
	write(`[{"id":"xss-login","title":"XSS no login","severity":"high"}]`)
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}
	data, _ = loadData(db)
	if len(data.Findings) != 1 || data.Findings[0].ID != id || data.Findings[0].Title != "XSS no login" || data.Findings[0].Status != "closed" {
		t.Fatalf("id estável não preservado: %+v", data.Findings)
	}
	// remover da fonte arquiva (não apaga)
	write(`[]`)
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}
	data, _ = loadData(db)
	if len(data.Findings) != 0 {
		t.Fatalf("achado removido deveria estar arquivado: %+v", data.Findings)
	}
	// reaparecer restaura mesmo id/status
	write(`[{"id":"xss-login","title":"XSS no login","severity":"high"}]`)
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}
	data, _ = loadData(db)
	if len(data.Findings) != 1 || data.Findings[0].ID != id || data.Findings[0].Status != "closed" {
		t.Fatalf("achado reativado perdeu estado: %+v", data.Findings)
	}
	// symlink para fora não entra no índice
	outside := filepath.Join(root, "secret.txt")
	if err := os.WriteFile(outside, []byte("segredo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(proj, "link.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := syncWorkers(workers, db); err != nil {
		t.Fatal(err)
	}
	data, _ = loadData(db)
	for _, f := range data.Files {
		if f.Relpath == "link.txt" {
			t.Fatalf("symlink indexado: %+v", f)
		}
	}
}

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

func TestParseFindingsJSONEdges(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) string {
		path := filepath.Join(dir, "findings.json")
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	items, err := parseFindingsJSON(write(`{"findings":[{"id":"a","title":"Wrapper","severity":"Alta","status":"close","evidence":["e1","e2"]}]}`))
	if err != nil || len(items) != 1 || items[0].Title != "Wrapper" || items[0].Severity != "high" || items[0].Status != "closed" || len(items[0].Evidence) != 2 {
		t.Fatalf("wrapper: %+v %v", items, err)
	}

	items, err = parseFindingsJSON(write(`[{"title":"Sem status","severity":"baixo"}]`))
	if err != nil || len(items) != 1 || items[0].Status != "open" || items[0].Severity != "low" {
		t.Fatalf("defaults: %+v %v", items, err)
	}

	for _, body := range []string{`[{"severity":"high"}]`, `[{"title":"X","status":"invalido"}]`, `[{"title":"X","evidence":"nao-lista"}]`, `{`, `"texto"`} {
		if _, err := parseFindingsJSON(write(body)); err == nil {
			t.Errorf("esperado erro para %s", body)
		}
	}
}

func TestParseFindingsMarkdownEdges(t *testing.T) {
	md := "## Achados\r\n### Alta - Falha com hífen\r\nCWE-89\r\n\r\n## Outra seção\r\n### Baixa — fora\r\n"
	items := parseFindingsMarkdown(md)
	if len(items) != 1 || items[0].Title != "Falha com hífen" || items[0].Severity != "high" || items[0].CWE == nil || *items[0].CWE != "CWE-89" {
		t.Fatalf("achados: %+v", items)
	}
	if items := parseFindingsMarkdown("sem seção de achados"); len(items) != 0 {
		t.Fatalf("esperado vazio: %+v", items)
	}
}
