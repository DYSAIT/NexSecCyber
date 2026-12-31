package main

import (
	"crypto/sha1"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed web/dist
var embeddedWeb embed.FS

const (
	maxBody = 1_000_000
	pageCSP = "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; " +
		"script-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'self'"
	fileCSP = "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src 'self' data:; object-src 'none'; frame-ancestors 'self'"
)

var plainTextExt = map[string]bool{
	".hdr": true, ".body": true, ".txt": true, ".log": true, ".jsonl": true, ".out": true,
	".err": true, ".rc": true, ".md": true, ".html": true, ".htm": true, ".xhtml": true,
}

type server struct {
	workers    string
	db         string
	targets    string
	web        fs.FS
	extraHosts map[string]bool
	auth       *authManager
	logger     *log.Logger
}

func newServer(workers, db string, web fs.FS, auth *authManager) *server {
	extra := map[string]bool{}
	for _, h := range strings.Split(os.Getenv("DASHBOARD_ALLOWED_HOSTS"), ",") {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			extra[h] = true
		}
	}
	targets := strings.TrimSpace(os.Getenv("DASHBOARD_TARGETS_DIR"))
	if targets == "" {
		targets = "targets"
	}
	return &server{
		workers:    workers,
		db:         db,
		targets:    targets,
		web:        web,
		extraHosts: extra,
		auth:       auth,
		logger:     log.New(os.Stderr, "dashboard: ", log.LstdFlags),
	}
}

func hostOnly(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if strings.HasPrefix(value, "[") {
		if idx := strings.Index(value, "]"); idx > 0 {
			return value[1:idx]
		}
	}
	if strings.Count(value, ":") == 1 {
		return strings.SplitN(value, ":", 2)[0]
	}
	return value
}

func (s *server) hostAllowed(r *http.Request) bool {
	host := hostOnly(r.Host)
	if host == "" {
		return false
	}
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return true
	}
	return s.extraHosts[host]
}

func (s *server) originAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

func securityHeaders(w http.ResponseWriter, csp string) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "SAMEORIGIN")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Content-Security-Policy", csp)
}

func writeJSON(w http.ResponseWriter, code int, obj interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(obj)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	securityHeaders(w, pageCSP)
	if !s.hostAllowed(r) {
		writeError(w, http.StatusForbidden, "host não permitido")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions && !s.originAllowed(r) {
		writeError(w, http.StatusForbidden, "origem não permitida")
		return
	}
	if r.URL.Path == "/api/login" && r.Method == http.MethodPost {
		s.handleLogin(w, r)
		return
	}
	if r.URL.Path == "/api/logout" && r.Method == http.MethodPost {
		s.handleLogout(w, r)
		return
	}
	if r.URL.Path == "/api/session" && r.Method == http.MethodGet {
		s.handleSession(w, r)
		return
	}
	if (strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/file") && !s.authenticated(r) {
		writeError(w, http.StatusUnauthorized, "não autenticado")
		return
	}
	switch {
	case r.URL.Path == "/api/data" && r.Method == http.MethodGet:
		data, err := loadData(s.db)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, data)
	case r.URL.Path == "/api/targets":
		s.handleTargets(w, r)
	case r.URL.Path == "/api/targets/active":
		s.handleTargetActive(w, r)
	case r.URL.Path == "/api/targets/remove":
		s.handleTargetRemove(w, r)
	case r.URL.Path == "/api/sync" && r.Method == http.MethodPost:
		if !requireJSON(w, r) {
			return
		}
		var body map[string]interface{}
		if err := decodeBody(w, r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		stats, err := syncWorkers(s.workers, s.db)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, stats)
	case strings.HasPrefix(r.URL.Path, "/api/findings/") && r.Method == http.MethodGet:
		s.handleFindingNumber(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/findings/") && strings.HasSuffix(r.URL.Path, "/status") && r.Method == http.MethodPost:
		s.handleFindingStatus(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/history/") && r.Method == http.MethodPost:
		s.handleHistoryEdit(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/history/") && r.Method == http.MethodDelete:
		s.handleHistoryDelete(w, r)
	case r.URL.Path == "/file" && r.Method == http.MethodGet:
		securityHeaders(w, fileCSP)
		s.handleFile(w, r)
	default:
		s.handleStatic(w, r)
	}
}

func requireJSON(w http.ResponseWriter, r *http.Request) bool {
	ct := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]))
	if ct != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type deve ser application/json")
		return false
	}
	return true
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst interface{}) error {
	reader := http.MaxBytesReader(w, r.Body, maxBody)
	dec := json.NewDecoder(reader)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("JSON inválido: %w", err)
	}
	return nil
}

func idFromPath(path, prefix string) (int64, error) {
	rest := strings.TrimPrefix(path, prefix)
	part := strings.SplitN(strings.Trim(rest, "/"), "/", 2)[0]
	id, err := strconv.ParseInt(part, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("id inválido")
	}
	return id, nil
}

func (s *server) handleFindingNumber(w http.ResponseWriter, r *http.Request) {
	num, err := idFromPath(r.URL.Path, "/api/findings/")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	data, err := loadData(s.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, f := range data.Findings {
		if f.Number == num {
			writeJSON(w, http.StatusOK, f)
			return
		}
	}
	writeError(w, http.StatusNotFound, "achado não encontrado")
}

func (s *server) handleFindingStatus(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	fid, err := idFromPath(r.URL.Path, "/api/findings/")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var payload struct {
		Status   string  `json:"status"`
		Note     *string `json:"note"`
		NoteOnly bool    `json:"note_only"`
	}
	if err := decodeBody(w, r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	status, err := setStatus(fid, payload.Status, payload.Note, s.db, payload.NoteOnly)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "status": status})
}

func (s *server) handleHistoryEdit(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	hid, err := idFromPath(r.URL.Path, "/api/history/")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var payload struct {
		Note string `json:"note"`
	}
	if err := decodeBody(w, r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	note := strings.TrimSpace(payload.Note)
	if note == "" {
		writeError(w, http.StatusBadRequest, "nota vazia")
		return
	}
	if err := updateHistoryNote(hid, note, s.db); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) handleHistoryDelete(w http.ResponseWriter, r *http.Request) {
	hid, err := idFromPath(r.URL.Path, "/api/history/")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := deleteHistory(hid, s.db); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func safeJoin(base, rel string) (string, bool) {
	baseResolved, err := filepath.EvalSymlinks(base)
	if err != nil {
		return "", false
	}
	target := filepath.Join(baseResolved, filepath.FromSlash(rel))
	targetResolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		return "", false
	}
	r, err := filepath.Rel(baseResolved, targetResolved)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) || filepath.IsAbs(r) {
		return "", false
	}
	return targetResolved, true
}

func (s *server) handleFile(w http.ResponseWriter, r *http.Request) {
	project := r.URL.Query().Get("project")
	rel := r.URL.Query().Get("path")
	if project == "" || rel == "" || strings.ContainsAny(project, `/\`) || project == "." || project == ".." {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	base := filepath.Join(s.workers, project)
	info, err := os.Stat(base)
	if err != nil || !info.IsDir() {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	target, ok := safeJoin(base, rel)
	if !ok {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	st, err := os.Stat(target)
	if err != nil || !st.Mode().IsRegular() {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	ext := strings.ToLower(filepath.Ext(target))
	ctype := ""
	if plainTextExt[ext] {
		ctype = "text/plain; charset=utf-8"
	} else {
		ctype = mime.TypeByExtension(ext)
		if ctype == "" {
			ctype = "application/octet-stream"
		}
	}
	// CSP sandbox + nosniff já aplicados por securityHeaders(w, fileCSP)
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, target)
}

func (s *server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	if strings.Contains(name, "..") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	data, err := fs.ReadFile(s.web, name)
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	ctype := mime.TypeByExtension(filepath.Ext(name))
	if ctype == "" {
		ctype = http.DetectContentType(data)
	}
	if strings.HasPrefix(strings.ToLower(ctype), "text/") || ctype == "application/javascript" || ctype == "image/svg+xml" {
		if !strings.Contains(ctype, "charset") {
			ctype += "; charset=utf-8"
		}
	}
	w.Header().Set("Content-Type", ctype)
	if name == "index.html" {
		w.Header().Set("Cache-Control", "no-store")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

func snapshotWorkers(dir string) string {
	h := sha1.New()
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		fmt.Fprintf(h, "%s|%d|%d|%t\n", path, info.ModTime().UnixNano(), info.Size(), d.IsDir())
		return nil
	})
	return fmt.Sprintf("%x", h.Sum(nil))
}

func watchWorkers(workers, db string, interval time.Duration, stop <-chan struct{}) {
	last := snapshotWorkers(workers)
	for {
		select {
		case <-stop:
			return
		case <-time.After(interval):
			snap := snapshotWorkers(workers)
			if snap != last {
				if _, err := syncWorkers(workers, db); err != nil {
					log.Printf("watch sync error: %v", err)
					continue
				}
				last = snap
			}
		}
	}
}

func main() {
	host := flag.String("host", "127.0.0.1", "host de escuta")
	port := flag.Int("port", 8787, "porta")
	workers := flag.String("workers", "workers", "diretório workers/")
	db := flag.String("db", "dashboard/workers.db", "arquivo SQLite")
	flag.Parse()

	password := os.Getenv("DASHBOARD_PASSWORD")
	if strings.TrimSpace(password) == "" {
		log.Fatal("DASHBOARD_PASSWORD não definido")
	}
	username := strings.TrimSpace(os.Getenv("DASHBOARD_USER"))
	if username == "" {
		username = "admin"
	}
	auth := newAuthManager(username, password)

	if _, err := syncWorkers(*workers, *db); err != nil {
		log.Printf("sync inicial: %v", err)
	}
	web, err := fs.Sub(embeddedWeb, "web/dist")
	if err != nil {
		log.Fatalf("frontend embutido ausente: %v", err)
	}
	stop := make(chan struct{})
	go watchWorkers(*workers, *db, 2*time.Second, stop)
	addr := fmt.Sprintf("%s:%d", *host, *port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           newServer(*workers, *db, web, auth),
		ReadHeaderTimeout: 10 * time.Second,
	}
	fmt.Printf("dashboard em http://%s (auto-sync ativo)\n", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
