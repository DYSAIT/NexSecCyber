package main

import (
	"crypto/sha1"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var statuses = []string{"open", "closed", "re-opened", "risk-accepted"}

var statusAliases = map[string]string{
	"open":          "open",
	"close":         "closed",
	"closed":        "closed",
	"re-open":       "re-opened",
	"reopen":        "re-opened",
	"re-opened":     "re-opened",
	"reopened":      "re-opened",
	"risk-accept":   "risk-accepted",
	"risk-accepted": "risk-accepted",
	"risk-acepto":   "risk-accepted",
}

var fileKinds = map[string]string{
	".md": "report", ".txt": "text", ".log": "log", ".json": "json", ".jsonl": "jsonl",
	".xml": "xml", ".html": "html", ".htm": "html", ".png": "image", ".jpg": "image",
	".jpeg": "image", ".pdf": "pdf", ".hdr": "http-header", ".body": "http-body",
	".out": "output", ".err": "error", ".rc": "exit-code", ".sqlite": "database",
}

const schema = `
CREATE TABLE IF NOT EXISTS projects (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  path TEXT NOT NULL,
  target TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS findings (
  id INTEGER PRIMARY KEY,
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  key TEXT NOT NULL,
  title TEXT NOT NULL,
  severity TEXT NOT NULL DEFAULT 'info' CHECK (severity IN ('critical','high','medium','low','info')),
  description TEXT NOT NULL DEFAULT '',
  resolution TEXT,
  cwe TEXT,
  cvss REAL,
  status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','closed','re-opened','risk-accepted')),
  status_note TEXT,
  source_file TEXT,
  archived INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE (project_id, key)
);
CREATE TABLE IF NOT EXISTS finding_history (
  id INTEGER PRIMARY KEY,
  finding_id INTEGER NOT NULL REFERENCES findings(id) ON DELETE CASCADE,
  from_status TEXT,
  to_status TEXT NOT NULL,
  note TEXT,
  changed_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS files (
  id INTEGER PRIMARY KEY,
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  finding_id INTEGER REFERENCES findings(id) ON DELETE SET NULL,
  path TEXT NOT NULL,
  relpath TEXT NOT NULL,
  kind TEXT NOT NULL,
  size INTEGER NOT NULL DEFAULT 0,
  mtime REAL NOT NULL DEFAULT 0,
  sha256 TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE (project_id, relpath)
);
CREATE INDEX IF NOT EXISTS idx_findings_project ON findings(project_id);
CREATE INDEX IF NOT EXISTS idx_files_project ON files(project_id);
CREATE INDEX IF NOT EXISTS idx_files_finding ON files(finding_id);
`

type ParsedFinding struct {
	ID          string
	Title       string
	Severity    string
	Description string
	Resolution  *string
	CWE         *string
	CVSS        *float64
	Status      string
	StatusNote  *string
	Evidence    []string
}

type SyncStats struct {
	Projects int `json:"projects"`
	Findings int `json:"findings"`
	Files    int `json:"files"`
}

type Project struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Target   string `json:"target"`
	Findings int    `json:"findings"`
	Files    int    `json:"files"`
}

type Finding struct {
	ID            int64    `json:"id"`
	Number        int64    `json:"number"`
	ProjectID     int64    `json:"project_id"`
	Project       string   `json:"project"`
	Title         string   `json:"title"`
	Severity      string   `json:"severity"`
	Status        string   `json:"status"`
	StatusNote    *string  `json:"status_note"`
	Description   string   `json:"description"`
	Resolution    *string  `json:"resolution"`
	CWE           *string  `json:"cwe"`
	CVSS          *float64 `json:"cvss"`
	SourceFile    string   `json:"source_file"`
	EvidenceCount int      `json:"evidence_count"`
}

type FileEntry struct {
	ID        int64   `json:"id"`
	ProjectID int64   `json:"project_id"`
	Project   string  `json:"project"`
	Relpath   string  `json:"relpath"`
	Kind      string  `json:"kind"`
	Size      int64   `json:"size"`
	Mtime     float64 `json:"mtime"`
	FindingID *int64  `json:"finding_id"`
	SHA256    *string `json:"sha256"`
	Tool      string  `json:"tool"`
}

type HistoryEntry struct {
	ID         int64   `json:"id"`
	FindingID  int64   `json:"finding_id"`
	FromStatus *string `json:"from_status"`
	ToStatus   string  `json:"to_status"`
	Note       *string `json:"note"`
	ChangedAt  string  `json:"changed_at"`
}

type DataResponse struct {
	Projects []Project      `json:"projects"`
	Findings []Finding      `json:"findings"`
	Files    []FileEntry    `json:"files"`
	History  []HistoryEntry `json:"history"`
	Statuses []string       `json:"statuses"`
}

func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func connect(dbPath string) (*sql.DB, error) {
	if dir := filepath.Dir(dbPath); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	dsn := "file:" + dbPath + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	rows, err := db.Query("PRAGMA table_info(findings)")
	if err != nil {
		db.Close()
		return nil, err
	}
	hasResolution, hasArchived := false, false
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			if name == "resolution" {
				hasResolution = true
			}
			if name == "archived" {
				hasArchived = true
			}
		}
	}
	rows.Close()
	if !hasResolution {
		if _, err := db.Exec("ALTER TABLE findings ADD COLUMN resolution TEXT"); err != nil {
			db.Close()
			return nil, err
		}
	}
	if !hasArchived {
		if _, err := db.Exec("ALTER TABLE findings ADD COLUMN archived INTEGER NOT NULL DEFAULT 0"); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

func normalizeStatus(value string) (string, error) {
	key := strings.ToLower(strings.TrimSpace(value))
	out, ok := statusAliases[key]
	if !ok {
		return "", fmt.Errorf("status inválido: %q (use: %s)", value, strings.Join(statuses, ", "))
	}
	return out, nil
}

func slug(title string) string {
	norm := regexp.MustCompile(`\s+`).ReplaceAllString(strings.ToLower(strings.TrimSpace(title)), " ")
	sum := sha1.Sum([]byte(norm))
	return hex.EncodeToString(sum[:])[:16]
}

func mapSeverity(label string) string {
	low := strings.ToLower(label)
	switch {
	case strings.Contains(low, "crít") || strings.Contains(low, "crit"):
		return "critical"
	case strings.Contains(low, "alto") || strings.Contains(low, "alta") || strings.Contains(low, "high"):
		return "high"
	case strings.Contains(low, "médio") || strings.Contains(low, "medio") || strings.Contains(low, "média") || strings.Contains(low, "media") || strings.Contains(low, "medium"):
		return "medium"
	case strings.Contains(low, "baixo") || strings.Contains(low, "baixa") || strings.Contains(low, "low"):
		return "low"
	default:
		return "info"
	}
}

var (
	reCWE         = regexp.MustCompile(`CWE-\d+`)
	reCVSS        = regexp.MustCompile(`(?i)CVSS`)
	reCVSSVersion = regexp.MustCompile(`(?i)^\s*:?\s*v?(?:2\.0|3\.0|3\.1|4\.0)\b`)
	reNumber      = regexp.MustCompile(`\d+(?:\.\d+)?`)
	reAchados     = regexp.MustCompile(`(?i)^##\s+Achados\b`)
	reH2          = regexp.MustCompile(`^##\s+\S`)
	reH3          = regexp.MustCompile(`^###\s+(.+)$`)
)

func extractCVSS(text string) *float64 {
	loc := reCVSS.FindStringIndex(text)
	if loc == nil {
		return nil
	}
	rest := text[loc[1]:]
	if m := reCVSSVersion.FindString(rest); m != "" {
		rest = rest[len(m):]
	}
	m := reNumber.FindString(rest)
	if m == "" {
		return nil
	}
	var cv float64
	fmt.Sscanf(m, "%f", &cv)
	if cv < 0 || cv > 10 {
		return nil
	}
	return &cv
}

func parseFindingsMarkdown(md string) []ParsedFinding {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	start := -1
	for i, l := range lines {
		if reAchados.MatchString(strings.TrimSpace(l)) {
			start = i
			break
		}
	}
	if start < 0 {
		return nil
	}
	var section []string
	for _, l := range lines[start+1:] {
		if reH2.MatchString(l) {
			break
		}
		section = append(section, l)
	}
	type item struct {
		title    string
		severity string
		lines    []string
	}
	var items []item
	cur := -1
	for _, l := range section {
		if m := reH3.FindStringSubmatch(l); m != nil {
			heading := strings.TrimSpace(m[1])
			_, title := heading, heading
			sevLabel := ""
			if idx := strings.Index(heading, "—"); idx >= 0 {
				sevLabel, title = heading[:idx], heading[idx+len("—"):]
			} else if idx := strings.Index(heading, " - "); idx >= 0 {
				sevLabel, title = heading[:idx], heading[idx+3:]
			}
			items = append(items, item{title: strings.TrimSpace(title), severity: mapSeverity(sevLabel)})
			cur = len(items) - 1
		} else if cur >= 0 {
			items[cur].lines = append(items[cur].lines, l)
		}
	}
	out := make([]ParsedFinding, 0, len(items))
	for _, it := range items {
		if strings.HasPrefix(it.title, "<") && strings.HasSuffix(it.title, ">") {
			continue
		}
		desc := strings.TrimSpace(strings.Join(it.lines, "\n"))
		f := ParsedFinding{Title: it.title, Severity: it.severity, Description: desc, Status: "open"}
		if m := reCWE.FindString(desc); m != "" {
			f.CWE = &m
		}
		f.CVSS = extractCVSS(desc)
		out = append(out, f)
	}
	return out
}

func parseFindingsJSON(path string) ([]ParsedFinding, error) {
	rawBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw json.RawMessage
	if err := json.Unmarshal(rawBytes, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var items []json.RawMessage
	var wrapper struct {
		Findings []json.RawMessage `json:"findings"`
	}
	if err := json.Unmarshal(raw, &wrapper); err == nil && wrapper.Findings != nil {
		items = wrapper.Findings
	} else {
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, fmt.Errorf("%s: esperado array de findings", path)
		}
	}
	type findingJSON struct {
		ID          string          `json:"id"`
		Title       string          `json:"title"`
		Severity    string          `json:"severity"`
		Status      string          `json:"status"`
		CWE         *string         `json:"cwe"`
		CVSS        *float64        `json:"cvss"`
		Description string          `json:"description"`
		Resolution  *string         `json:"resolution"`
		StatusNote  *string         `json:"status_note"`
		Evidence    json.RawMessage `json:"evidence"`
	}
	out := make([]ParsedFinding, 0, len(items))
	for i, rawItem := range items {
		var item findingJSON
		if err := json.Unmarshal(rawItem, &item); err != nil {
			return nil, fmt.Errorf("%s: item %d inválido: %w", path, i+1, err)
		}
		title := strings.TrimSpace(item.Title)
		if title == "" {
			return nil, fmt.Errorf("%s: item %d sem title", path, i+1)
		}
		status := item.Status
		if status == "" {
			status = "open"
		}
		normStatus, err := normalizeStatus(status)
		if err != nil {
			return nil, fmt.Errorf("%s: item %d: %w", path, i+1, err)
		}
		evidence := []string{}
		if len(item.Evidence) > 0 && string(item.Evidence) != "null" {
			var rawEv []interface{}
			if err := json.Unmarshal(item.Evidence, &rawEv); err != nil {
				return nil, fmt.Errorf("%s: item %d evidence deve ser lista", path, i+1)
			}
			for _, e := range rawEv {
				evidence = append(evidence, fmt.Sprint(e))
			}
		}
		out = append(out, ParsedFinding{
			ID:          strings.TrimSpace(item.ID),
			Title:       title,
			Severity:    mapSeverity(item.Severity),
			Description: strings.TrimSpace(item.Description),
			Resolution:  item.Resolution,
			CWE:         item.CWE,
			CVSS:        item.CVSS,
			Status:      normStatus,
			StatusNote:  item.StatusNote,
			Evidence:    evidence,
		})
	}
	return out, nil
}

func loadFindings(projectDir string) ([]ParsedFinding, string, error) {
	jsonPath := filepath.Join(projectDir, "findings.json")
	var jsonItems []ParsedFinding
	hasJSON := false
	if st, err := os.Stat(jsonPath); err == nil && !st.IsDir() {
		items, err := parseFindingsJSON(jsonPath)
		if err != nil {
			return nil, "findings.json", err
		}
		if len(items) > 0 {
			return items, "findings.json", nil
		}
		jsonItems, hasJSON = items, true
	}
	report := filepath.Join(projectDir, "RELATORIO.md")
	if b, err := os.ReadFile(report); err == nil {
		return parseFindingsMarkdown(string(b)), "RELATORIO.md", nil
	}
	if hasJSON {
		return jsonItems, "findings.json", nil
	}
	return nil, "", nil
}

func upsertProject(tx *sql.Tx, name, path, now string) (int64, error) {
	var id int64
	err := tx.QueryRow("SELECT id FROM projects WHERE name = ?", name).Scan(&id)
	if err == nil {
		_, err = tx.Exec("UPDATE projects SET path = ?, updated_at = ? WHERE id = ?", path, now, id)
		return id, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	res, err := tx.Exec("INSERT INTO projects (name, path, target, created_at, updated_at) VALUES (?, ?, ?, ?, ?)", name, path, name, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func findingKey(f ParsedFinding) string {
	if id := strings.TrimSpace(f.ID); id != "" {
		return "id:" + id
	}
	return slug(f.Title)
}

func upsertFinding(tx *sql.Tx, projectID int64, f ParsedFinding, sourceFile, now string) (int64, error) {
	key := findingKey(f)
	var id int64
	err := tx.QueryRow("SELECT id FROM findings WHERE project_id = ? AND key = ?", projectID, key).Scan(&id)
	if err == nil {
		_, err = tx.Exec(`UPDATE findings SET title = ?, severity = ?, description = ?, resolution = ?,
			cwe = ?, cvss = ?, source_file = ?, archived = 0, updated_at = ? WHERE id = ?`,
			f.Title, f.Severity, f.Description, f.Resolution, f.CWE, f.CVSS, sourceFile, now, id)
		return id, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	status := f.Status
	if status == "" {
		status = "open"
	}
	res, err := tx.Exec(`INSERT INTO findings (project_id, key, title, severity, description, resolution, cwe, cvss,
		status, status_note, source_file, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		projectID, key, f.Title, f.Severity, f.Description, f.Resolution, f.CWE, f.CVSS,
		status, f.StatusNote, sourceFile, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func sha256File(path string) *string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil
	}
	sum := hex.EncodeToString(h.Sum(nil))
	return &sum
}

func syncWorkers(workersDir, dbPath string) (SyncStats, error) {
	stats := SyncStats{}
	db, err := connect(dbPath)
	if err != nil {
		return stats, err
	}
	defer db.Close()
	entries, err := os.ReadDir(workersDir)
	if err != nil {
		if os.IsNotExist(err) {
			return stats, nil
		}
		return stats, err
	}
	now := nowISO()
	tx, err := db.Begin()
	if err != nil {
		return stats, err
	}
	defer tx.Rollback()
	seenProjects := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		projName := entry.Name()
		seenProjects[projName] = true
		projDir := filepath.Join(workersDir, projName)
		parsed, source, err := loadFindings(projDir)
		if err != nil {
			log.Printf("sync %s: %v", projName, err)
			continue
		}
		stats.Projects++
		projectID, err := upsertProject(tx, projName, projDir, now)
		if err != nil {
			return stats, err
		}
		type parsedRef struct {
			id int64
			f  ParsedFinding
		}
		var refs []parsedRef
		for _, f := range parsed {
			fid, err := upsertFinding(tx, projectID, f, source, now)
			if err != nil {
				return stats, err
			}
			refs = append(refs, parsedRef{id: fid, f: f})
		}
		stats.Findings += len(refs)
		keep := make([]interface{}, 0, len(refs)+1)
		keep = append(keep, projectID)
		for _, r := range refs {
			keep = append(keep, r.id)
		}
		if len(refs) > 0 {
			marks := strings.TrimRight(strings.Repeat("?,", len(refs)), ",")
			if _, err := tx.Exec(fmt.Sprintf("UPDATE findings SET archived = 1 WHERE project_id = ? AND id NOT IN (%s)", marks), keep...); err != nil {
				return stats, err
			}
		} else {
			if _, err := tx.Exec("UPDATE findings SET archived = 1 WHERE project_id = ?", projectID); err != nil {
				return stats, err
			}
		}
		explicit := map[string]int64{}
		for _, r := range refs {
			for _, rel := range r.f.Evidence {
				explicit[rel] = r.id
			}
		}
		if _, err := tx.Exec("UPDATE files SET finding_id = NULL WHERE project_id = ?", projectID); err != nil {
			return stats, err
		}
		var relpaths []string
		err = filepath.WalkDir(projDir, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(projDir, path)
			if err != nil {
				return nil
			}
			relpath := filepath.ToSlash(rel)
			relpaths = append(relpaths, relpath)
			info, err := d.Info()
			var size int64
			var mtime float64
			if err == nil {
				size = info.Size()
				mtime = float64(info.ModTime().UnixNano()) / 1e9
			}
			kind := fileKinds[strings.ToLower(filepath.Ext(path))]
			if kind == "" {
				kind = "other"
			}
			var fileID, oldSize int64
			var oldMtime float64
			var oldSHA sql.NullString
			err = tx.QueryRow("SELECT id, size, mtime, sha256 FROM files WHERE project_id = ? AND relpath = ?",
				projectID, relpath).Scan(&fileID, &oldSize, &oldMtime, &oldSHA)
			var digest *string
			if err == nil && oldSize == size && oldMtime == mtime && oldSHA.Valid {
				sum := oldSHA.String
				digest = &sum
			} else {
				digest = sha256File(path)
			}
			if err == nil {
				_, err = tx.Exec(`UPDATE files SET path = ?, kind = ?, size = ?, mtime = ?, sha256 = ?,
					updated_at = ? WHERE id = ?`, path, kind, size, mtime, digest, now, fileID)
			} else if errors.Is(err, sql.ErrNoRows) {
				res, execErr := tx.Exec(`INSERT INTO files (project_id, path, relpath, kind, size, mtime, sha256,
					created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
					projectID, path, relpath, kind, size, mtime, digest, now, now)
				if execErr != nil {
					return execErr
				}
				fileID, _ = res.LastInsertId()
				err = nil
			}
			if err != nil {
				return err
			}
			stats.Files++
			if fid, ok := explicit[relpath]; ok {
				if _, err := tx.Exec("UPDATE files SET finding_id = ? WHERE id = ?", fid, fileID); err != nil {
					return err
				}
			} else {
				base := filepath.Base(path)
				baseRe := regexp.MustCompile(`(^|[^\w])` + regexp.QuoteMeta(base) + `([^\w]|$)`)
				for _, r := range refs {
					blob := r.f.Title + "\n" + r.f.Description
					if baseRe.MatchString(blob) {
						if _, err := tx.Exec("UPDATE files SET finding_id = ? WHERE id = ?", r.id, fileID); err != nil {
							return err
						}
						break
					}
				}
			}
			return nil
		})
		if err != nil {
			return stats, err
		}
		seen := map[string]bool{}
		for _, r := range relpaths {
			seen[r] = true
		}
		rows, err := tx.Query("SELECT id, relpath FROM files WHERE project_id = ?", projectID)
		if err != nil {
			return stats, err
		}
		var gone []int64
		for rows.Next() {
			var id int64
			var rel string
			if err := rows.Scan(&id, &rel); err == nil && !seen[rel] {
				gone = append(gone, id)
			}
		}
		rows.Close()
		for _, id := range gone {
			if _, err := tx.Exec("DELETE FROM files WHERE id = ?", id); err != nil {
				return stats, err
			}
		}
	}
	if len(seenProjects) == 0 {
		if _, err := tx.Exec("DELETE FROM projects"); err != nil {
			return stats, err
		}
	} else {
		marks := strings.TrimRight(strings.Repeat("?,", len(seenProjects)), ",")
		args := make([]interface{}, 0, len(seenProjects))
		for name := range seenProjects {
			args = append(args, name)
		}
		if _, err := tx.Exec("DELETE FROM projects WHERE name NOT IN ("+marks+")", args...); err != nil {
			return stats, err
		}
	}
	if err := tx.Commit(); err != nil {
		return stats, err
	}
	return stats, nil
}

func setStatus(findingID int64, status string, note *string, dbPath string, forceNote bool) (string, error) {
	target, err := normalizeStatus(status)
	if err != nil {
		return "", err
	}
	db, err := connect(dbPath)
	if err != nil {
		return "", err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var oldStatus string
	var oldNote sql.NullString
	if err := tx.QueryRow("SELECT status, status_note FROM findings WHERE id = ?", findingID).Scan(&oldStatus, &oldNote); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("finding %d não encontrado", findingID)
		}
		return "", err
	}
	now := nowISO()
	if oldStatus != target {
		keepNote := note
		if note == nil || *note == "" {
			if oldNote.Valid {
				keepNote = &oldNote.String
			} else {
				keepNote = nil
			}
		}
		if _, err := tx.Exec("UPDATE findings SET status = ?, status_note = ?, updated_at = ? WHERE id = ?", target, keepNote, now, findingID); err != nil {
			return "", err
		}
		if _, err := tx.Exec("INSERT INTO finding_history (finding_id, from_status, to_status, note, changed_at) VALUES (?, ?, ?, ?, ?)", findingID, oldStatus, target, note, now); err != nil {
			return "", err
		}
	} else if note != nil && ((!oldNote.Valid || *note != oldNote.String) || forceNote) {
		if _, err := tx.Exec("UPDATE findings SET status_note = ?, updated_at = ? WHERE id = ?", *note, now, findingID); err != nil {
			return "", err
		}
		if _, err := tx.Exec("INSERT INTO finding_history (finding_id, from_status, to_status, note, changed_at) VALUES (?, ?, ?, ?, ?)", findingID, oldStatus, target, note, now); err != nil {
			return "", err
		}
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return target, nil
}

func updateHistoryNote(historyID int64, note, dbPath string) error {
	db, err := connect(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var findingID int64
	if err := tx.QueryRow("SELECT finding_id FROM finding_history WHERE id = ?", historyID).Scan(&findingID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("histórico %d não encontrado", historyID)
		}
		return err
	}
	if _, err := tx.Exec("UPDATE finding_history SET note = ? WHERE id = ?", note, historyID); err != nil {
		return err
	}
	var latest sql.NullString
	err = tx.QueryRow("SELECT note FROM finding_history WHERE finding_id = ? AND note IS NOT NULL AND note != '' ORDER BY id DESC LIMIT 1", findingID).Scan(&latest)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var noteVal *string
	if latest.Valid {
		noteVal = &latest.String
	}
	if _, err := tx.Exec("UPDATE findings SET status_note = ?, updated_at = ? WHERE id = ?", noteVal, nowISO(), findingID); err != nil {
		return err
	}
	return tx.Commit()
}

func deleteHistory(historyID int64, dbPath string) error {
	db, err := connect(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var findingID int64
	if err := tx.QueryRow("SELECT finding_id FROM finding_history WHERE id = ?", historyID).Scan(&findingID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("histórico %d não encontrado", historyID)
		}
		return err
	}
	if _, err := tx.Exec("DELETE FROM finding_history WHERE id = ?", historyID); err != nil {
		return err
	}
	var latest sql.NullString
	err = tx.QueryRow("SELECT note FROM finding_history WHERE finding_id = ? AND note IS NOT NULL AND note != '' ORDER BY id DESC LIMIT 1", findingID).Scan(&latest)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var noteVal *string
	if latest.Valid {
		noteVal = &latest.String
	}
	if _, err := tx.Exec("UPDATE findings SET status_note = ?, updated_at = ? WHERE id = ?", noteVal, nowISO(), findingID); err != nil {
		return err
	}
	return tx.Commit()
}

func evidenceTool(relpath string) string {
	parts := strings.Split(relpath, "/")
	if len(parts) >= 2 && parts[0] == "evidence" {
		return parts[1]
	}
	if parts[0] == "reports" {
		return "reports"
	}
	return "project"
}

func loadData(dbPath string) (DataResponse, error) {
	resp := DataResponse{Statuses: statuses, Projects: []Project{}, Findings: []Finding{}, Files: []FileEntry{}, History: []HistoryEntry{}}
	db, err := connect(dbPath)
	if err != nil {
		return resp, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT p.id, p.name, COALESCE(p.target,''), COUNT(DISTINCT f.id), COUNT(DISTINCT fl.id)
		FROM projects p LEFT JOIN findings f ON f.project_id = p.id AND f.archived = 0
		LEFT JOIN files fl ON fl.project_id = p.id GROUP BY p.id ORDER BY p.name`)
	if err != nil {
		return resp, err
	}
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Target, &p.Findings, &p.Files); err != nil {
			rows.Close()
			return resp, err
		}
		resp.Projects = append(resp.Projects, p)
	}
	rows.Close()

	rows, err = db.Query(`SELECT f.id, f.project_id, p.name, f.title, f.severity, f.status, f.status_note,
		f.description, f.resolution, f.cwe, f.cvss, COALESCE(f.source_file,''),
		(SELECT COUNT(*) FROM files fl WHERE fl.finding_id = f.id)
		FROM findings f JOIN projects p ON p.id = f.project_id WHERE f.archived = 0 ORDER BY f.id`)
	if err != nil {
		return resp, err
	}
	for rows.Next() {
		var f Finding
		var statusNote, resolution, cwe sql.NullString
		var cvss sql.NullFloat64
		if err := rows.Scan(&f.ID, &f.ProjectID, &f.Project, &f.Title, &f.Severity, &f.Status, &statusNote,
			&f.Description, &resolution, &cwe, &cvss, &f.SourceFile, &f.EvidenceCount); err != nil {
			rows.Close()
			return resp, err
		}
		if statusNote.Valid {
			f.StatusNote = &statusNote.String
		}
		if resolution.Valid {
			f.Resolution = &resolution.String
		}
		if cwe.Valid {
			f.CWE = &cwe.String
		}
		if cvss.Valid {
			f.CVSS = &cvss.Float64
		}
		f.Number = int64(len(resp.Findings) + 1)
		resp.Findings = append(resp.Findings, f)
	}
	rows.Close()

	rows, err = db.Query(`SELECT fl.id, fl.project_id, p.name, fl.relpath, fl.kind, fl.size, fl.mtime, fl.finding_id, fl.sha256
		FROM files fl JOIN projects p ON p.id = fl.project_id ORDER BY fl.relpath`)
	if err != nil {
		return resp, err
	}
	for rows.Next() {
		var f FileEntry
		var fid sql.NullInt64
		var sha sql.NullString
		if err := rows.Scan(&f.ID, &f.ProjectID, &f.Project, &f.Relpath, &f.Kind, &f.Size, &f.Mtime, &fid, &sha); err != nil {
			rows.Close()
			return resp, err
		}
		if fid.Valid {
			f.FindingID = &fid.Int64
		}
		if sha.Valid {
			f.SHA256 = &sha.String
		}
		f.Tool = evidenceTool(f.Relpath)
		resp.Files = append(resp.Files, f)
	}
	rows.Close()

	rows, err = db.Query(`SELECT h.id, h.finding_id, h.from_status, h.to_status, h.note, h.changed_at
		FROM finding_history h JOIN findings f ON f.id = h.finding_id WHERE f.archived = 0 ORDER BY h.id DESC`)
	if err != nil {
		return resp, err
	}
	for rows.Next() {
		var h HistoryEntry
		var from, note sql.NullString
		if err := rows.Scan(&h.ID, &h.FindingID, &from, &h.ToStatus, &note, &h.ChangedAt); err != nil {
			rows.Close()
			return resp, err
		}
		if from.Valid {
			h.FromStatus = &from.String
		}
		if note.Valid {
			h.Note = &note.String
		}
		resp.History = append(resp.History, h)
	}
	rows.Close()
	sort.SliceStable(resp.Projects, func(i, j int) bool { return resp.Projects[i].Name < resp.Projects[j].Name })
	return resp, nil
}

// ponytail: link heuristic requires filename as substring in description; add explicit evidence relpaths when false positives matter.
