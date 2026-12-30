#!/usr/bin/env python3
"""SQLite store + auto-sync for workers/<projeto>/ evidence and findings.

Usage:
  python3 dashboard/workers_db.py sync [--workers DIR] [--db PATH]
  python3 dashboard/workers_db.py findings [--project NAME] [--status STATUS]
  python3 dashboard/workers_db.py status <finding_id> <open|closed|re-opened|risk-accepted> [--note TEXT]
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import sqlite3
import sys
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DEFAULT_WORKERS = ROOT / "workers"
DEFAULT_DB = Path(__file__).resolve().parent / "workers.db"

SEVERITIES = ("critical", "high", "medium", "low", "info")
STATUSES = ("open", "closed", "re-opened", "risk-accepted")
STATUS_ALIASES = {
    "open": "open",
    "close": "closed",
    "closed": "closed",
    "re-open": "re-opened",
    "reopen": "re-opened",
    "re-opened": "re-opened",
    "reopened": "re-opened",
    "risk-accept": "risk-accepted",
    "risk-accepted": "risk-accepted",
    "risk-acepto": "risk-accepted",
}

SCHEMA = """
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
"""

FILE_KINDS = {
    ".md": "report",
    ".txt": "text",
    ".log": "log",
    ".json": "json",
    ".jsonl": "jsonl",
    ".xml": "xml",
    ".html": "html",
    ".htm": "html",
    ".png": "image",
    ".jpg": "image",
    ".jpeg": "image",
    ".pdf": "pdf",
    ".hdr": "http-header",
    ".body": "http-body",
    ".out": "output",
    ".err": "error",
    ".rc": "exit-code",
    ".sqlite": "database",
}


def _now() -> str:
    return datetime.now(timezone.utc).isoformat(timespec="seconds")


def connect(db_path: Path | str = DEFAULT_DB) -> sqlite3.Connection:
    conn = sqlite3.connect(db_path)
    conn.row_factory = sqlite3.Row
    conn.execute("PRAGMA foreign_keys = ON")
    conn.executescript(SCHEMA)
    cols = {r["name"] for r in conn.execute("PRAGMA table_info(findings)")}
    if "resolution" not in cols:
        conn.execute("ALTER TABLE findings ADD COLUMN resolution TEXT")
    return conn


def normalize_status(value: str) -> str:
    key = value.strip().lower()
    if key not in STATUS_ALIASES:
        raise ValueError(f"status inválido: {value!r} (use: {', '.join(STATUSES)})")
    return STATUS_ALIASES[key]


def _slug(title: str) -> str:
    norm = re.sub(r"\s+", " ", title.strip().lower())
    return hashlib.sha1(norm.encode("utf-8")).hexdigest()[:16]


def _severity(label: str) -> str:
    low = label.lower()
    if "crít" in low or "crit" in low:
        return "critical"
    if "alto" in low or "high" in low:
        return "high"
    if "médio" in low or "medio" in low or "medium" in low:
        return "medium"
    if "baixo" in low or "low" in low:
        return "low"
    return "info"


def _parse_findings(md_text: str) -> list[dict]:
    """Extract findings from `## Achados` section (### <severity> — <title>)."""
    lines = md_text.splitlines()
    try:
        start = next(i for i, l in enumerate(lines) if re.match(r"^##\s+Achados\b", l.strip(), re.I))
    except StopIteration:
        return []
    section: list[str] = []
    for line in lines[start + 1:]:
        if re.match(r"^##\s+\S", line):
            break
        section.append(line)
    findings: list[dict] = []
    current: dict | None = None
    for line in section:
        m = re.match(r"^###\s+(.+)$", line)
        if m:
            if current:
                findings.append(current)
            heading = m.group(1).strip()
            if "—" in heading or " - " in heading:
                sep = "—" if "—" in heading else " - "
                sev_label, title = heading.split(sep, 1)
            else:
                sev_label, title = "", heading
            current = {"title": title.strip(), "severity": _severity(sev_label), "lines": []}
        elif current is not None:
            current["lines"].append(line)
    if current:
        findings.append(current)
    out = []
    for item in findings:
        desc = "\n".join(item["lines"]).strip()
        cwe_m = re.search(r"CWE-\d+", desc)
        cvss_m = re.search(r"CVSS[^\d]*(\d+(?:\.\d+)?)", desc, re.I)
        out.append({
            "title": item["title"],
            "severity": item["severity"],
            "description": desc,
            "cwe": cwe_m.group(0) if cwe_m else None,
            "cvss": float(cvss_m.group(1)) if cvss_m else None,
        })
    return out


def _parse_findings_json(path: Path) -> list[dict]:
    """Read standard findings.json (list of finding objects; `{"findings": [...]}` accepted)."""
    raw = json.loads(path.read_text(encoding="utf-8"))
    if isinstance(raw, dict) and isinstance(raw.get("findings"), list):
        raw = raw["findings"]
    if not isinstance(raw, list):
        raise ValueError(f"{path}: esperado array de findings")
    out = []
    for i, item in enumerate(raw, 1):
        if not isinstance(item, dict) or not str(item.get("title") or "").strip():
            raise ValueError(f"{path}: item {i} sem title")
        cvss = item.get("cvss")
        if cvss is not None:
            cvss = float(cvss)
        evidence = item.get("evidence") or []
        if not isinstance(evidence, list):
            raise ValueError(f"{path}: item {i} evidence deve ser lista")
        out.append({
            "title": str(item["title"]).strip(),
            "severity": _severity(str(item.get("severity") or "")),
            "description": str(item.get("description") or "").strip(),
            "resolution": item.get("resolution"),
            "cwe": item.get("cwe"),
            "cvss": cvss,
            "status": normalize_status(str(item.get("status") or "open")),
            "status_note": item.get("status_note"),
            "evidence": [str(e) for e in evidence],
        })
    return out


def load_findings(project_dir: Path) -> tuple[list[dict], str | None]:
    """Findings from findings.json (canonical) or RELATORIO.md fallback."""
    json_path = project_dir / "findings.json"
    if json_path.is_file():
        return _parse_findings_json(json_path), "findings.json"
    report = project_dir / "RELATORIO.md"
    if report.is_file():
        return _parse_findings(report.read_text(encoding="utf-8", errors="replace")), "RELATORIO.md"
    return [], None


def _upsert_project(conn: sqlite3.Connection, name: str, path: str, now: str) -> int:
    row = conn.execute("SELECT id FROM projects WHERE name = ?", (name,)).fetchone()
    if row:
        conn.execute("UPDATE projects SET path = ?, updated_at = ? WHERE id = ?", (path, now, row["id"]))
        return row["id"]
    cur = conn.execute(
        "INSERT INTO projects (name, path, target, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
        (name, path, name, now, now),
    )
    return cur.lastrowid


def _upsert_finding(conn: sqlite3.Connection, project_id: int, f: dict, source_file: str, now: str) -> int:
    key = _slug(f["title"])
    row = conn.execute(
        "SELECT id FROM findings WHERE project_id = ? AND key = ?", (project_id, key)
    ).fetchone()
    if row:
        conn.execute(
            """UPDATE findings SET title = ?, severity = ?, description = ?, resolution = ?,
                   cwe = ?, cvss = ?, source_file = ?, updated_at = ? WHERE id = ?""",
            (f["title"], f["severity"], f["description"], f.get("resolution"),
             f["cwe"], f["cvss"], source_file, now, row["id"]),
        )
        return row["id"]
    cur = conn.execute(
        """INSERT INTO findings (project_id, key, title, severity, description, resolution, cwe, cvss,
               status, status_note, source_file, created_at, updated_at)
           VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)""",
        (project_id, key, f["title"], f["severity"], f["description"], f.get("resolution"),
         f["cwe"], f["cvss"], f.get("status", "open"), f.get("status_note"), source_file, now, now),
    )
    return cur.lastrowid


def _sha256(path: Path) -> str | None:
    try:
        h = hashlib.sha256()
        with path.open("rb") as fh:
            for chunk in iter(lambda: fh.read(65536), b""):
                h.update(chunk)
        return h.hexdigest()
    except OSError:
        return None


def sync_workers(workers_dir: Path | str = DEFAULT_WORKERS, db_path: Path | str = DEFAULT_DB) -> dict:
    """Scan workers/ and register projects, findings and evidence files in SQLite.

    Idempotent: re-running updates content/files and preserves manual finding status.
    """
    workers_dir = Path(workers_dir)
    now = _now()
    stats = {"projects": 0, "findings": 0, "files": 0}
    conn = connect(db_path)
    try:
        with conn:
            if not workers_dir.is_dir():
                return stats
            for proj in sorted(p for p in workers_dir.iterdir() if p.is_dir()):
                if proj.name.startswith("."):
                    continue
                stats["projects"] += 1
                project_id = _upsert_project(conn, proj.name, str(proj), now)

                # findings from findings.json (preferred) or RELATORIO.md
                parsed: list[tuple[int, dict]] = []
                findings, source = load_findings(proj)
                for f in findings:
                    fid = _upsert_finding(conn, project_id, f, source or "", now)
                    parsed.append((fid, f))
                stats["findings"] += len(parsed)
                keep = [fid for fid, _ in parsed]
                if keep:
                    marks = ",".join("?" * len(keep))
                    conn.execute(f"DELETE FROM findings WHERE project_id = ? AND id NOT IN ({marks})", (project_id, *keep))
                else:
                    conn.execute("DELETE FROM findings WHERE project_id = ?", (project_id,))
                explicit = {rel: fid for fid, f in parsed for rel in f.get("evidence", [])}

                # files/evidence (auto-registered)
                seen: set[str] = set()
                conn.execute("UPDATE files SET finding_id = NULL WHERE project_id = ?", (project_id,))
                for path in sorted(proj.rglob("*")):
                    if not path.is_file():
                        continue
                    relpath = path.relative_to(proj).as_posix()
                    seen.add(relpath)
                    try:
                        st = path.stat()
                        size, mtime = st.st_size, st.st_mtime
                    except OSError:
                        size, mtime = 0, 0
                    kind = FILE_KINDS.get(path.suffix.lower(), "other")
                    digest = _sha256(path)
                    existing = conn.execute(
                        "SELECT id FROM files WHERE project_id = ? AND relpath = ?",
                        (project_id, relpath),
                    ).fetchone()
                    if existing:
                        conn.execute(
                            """UPDATE files SET path = ?, kind = ?, size = ?, mtime = ?, sha256 = ?,
                                   updated_at = ? WHERE id = ?""",
                            (str(path), kind, size, mtime, digest, now, existing["id"]),
                        )
                        file_id = existing["id"]
                    else:
                        cur = conn.execute(
                            """INSERT INTO files (project_id, path, relpath, kind, size, mtime, sha256,
                                   created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)""",
                            (project_id, str(path), relpath, kind, size, mtime, digest, now, now),
                        )
                        file_id = cur.lastrowid
                    stats["files"] += 1

                    # link evidence: explicit `evidence` relpaths, else filename cited in description
                    if relpath in explicit:
                        conn.execute("UPDATE files SET finding_id = ? WHERE id = ?", (explicit[relpath], file_id))
                    else:
                        base = path.name
                        for fid, f in parsed:
                            blob = f["title"] + "\n" + f["description"]
                            if re.search(rf"(?<![\w]){re.escape(base)}(?![\w])", blob):
                                conn.execute("UPDATE files SET finding_id = ? WHERE id = ?", (fid, file_id))
                                break

                # drop rows for deleted files
                rows = conn.execute("SELECT id, relpath FROM files WHERE project_id = ?", (project_id,)).fetchall()
                gone = [r["id"] for r in rows if r["relpath"] not in seen]
                if gone:
                    conn.executemany("DELETE FROM files WHERE id = ?", [(i,) for i in gone])
    finally:
        conn.close()
    return stats


def set_status(finding_id: int, status: str, note: str | None = None, db_path: Path | str = DEFAULT_DB, force_note: bool = False) -> None:
    target = normalize_status(status)
    conn = connect(db_path)
    try:
        with conn:
            row = conn.execute("SELECT status, status_note FROM findings WHERE id = ?", (finding_id,)).fetchone()
            if not row:
                raise SystemExit(f"finding {finding_id} não encontrado")
            old = row["status"]
            if old != target:
                now = _now()
                keep_note = note if note not in (None, "") else row["status_note"]
                conn.execute(
                    "UPDATE findings SET status = ?, status_note = ?, updated_at = ? WHERE id = ?",
                    (target, keep_note, now, finding_id),
                )
                conn.execute(
                    "INSERT INTO finding_history (finding_id, from_status, to_status, note, changed_at) VALUES (?, ?, ?, ?, ?)",
                    (finding_id, old, target, note, now),
                )
            elif note is not None and (note != row["status_note"] or force_note):
                now = _now()
                conn.execute(
                    "UPDATE findings SET status_note = ?, updated_at = ? WHERE id = ?",
                    (note, now, finding_id),
                )
                conn.execute(
                    "INSERT INTO finding_history (finding_id, from_status, to_status, note, changed_at) VALUES (?, ?, ?, ?, ?)",
                    (finding_id, old, target, note, now),
                )
    finally:
        conn.close()


def update_history_note(history_id: int, note: str, db_path: Path | str = DEFAULT_DB) -> None:
    conn = connect(db_path)
    try:
        with conn:
            row = conn.execute("SELECT finding_id FROM finding_history WHERE id = ?", (history_id,)).fetchone()
            if not row:
                raise ValueError(f"histórico {history_id} não encontrado")
            conn.execute("UPDATE finding_history SET note = ? WHERE id = ?", (note, history_id))
            latest = conn.execute(
                "SELECT note FROM finding_history WHERE finding_id = ? AND note IS NOT NULL AND note != '' ORDER BY id DESC LIMIT 1",
                (row["finding_id"],),
            ).fetchone()
            conn.execute(
                "UPDATE findings SET status_note = ?, updated_at = ? WHERE id = ?",
                (latest["note"] if latest else None, _now(), row["finding_id"]),
            )
    finally:
        conn.close()

def delete_history(history_id: int, db_path: Path | str = DEFAULT_DB) -> None:
    conn = connect(db_path)
    try:
        with conn:
            row = conn.execute("SELECT finding_id FROM finding_history WHERE id = ?", (history_id,)).fetchone()
            if not row:
                raise ValueError(f"histórico {history_id} não encontrado")
            conn.execute("DELETE FROM finding_history WHERE id = ?", (history_id,))
            latest = conn.execute(
                "SELECT note FROM finding_history WHERE finding_id = ? AND note IS NOT NULL AND note != '' ORDER BY id DESC LIMIT 1",
                (row["finding_id"],),
            ).fetchone()
            conn.execute(
                "UPDATE findings SET status_note = ?, updated_at = ? WHERE id = ?",
                (latest["note"] if latest else None, _now(), row["finding_id"]),
            )
    finally:
        conn.close()

def list_findings(project: str | None = None, status: str | None = None, db_path: Path | str = DEFAULT_DB) -> list[sqlite3.Row]:
    conn = connect(db_path)
    try:
        q = """SELECT f.id, p.name AS project, f.severity, f.status, f.title, f.cwe, f.cvss,
                      f.status_note, f.source_file
               FROM findings f JOIN projects p ON p.id = f.project_id WHERE 1=1"""
        args: list = []
        if project:
            q += " AND p.name = ?"
            args.append(project)
        if status:
            q += " AND f.status = ?"
            args.append(normalize_status(status))
        q += " ORDER BY f.id"
        return conn.execute(q, args).fetchall()
    finally:
        conn.close()


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="SQLite store for workers/ pentest evidence")
    sub = parser.add_subparsers(dest="cmd", required=True)
    p_sync = sub.add_parser("sync", help="scan workers/ and sync to SQLite")
    p_sync.add_argument("--workers", default=str(DEFAULT_WORKERS))
    p_sync.add_argument("--db", default=str(DEFAULT_DB))
    p_list = sub.add_parser("findings", help="list findings")
    p_list.add_argument("--project")
    p_list.add_argument("--status")
    p_list.add_argument("--db", default=str(DEFAULT_DB))
    p_st = sub.add_parser("status", help="change finding status")
    p_st.add_argument("id", type=int)
    p_st.add_argument("status", help="open | closed | re-opened | risk-accepted")
    p_st.add_argument("--note")
    p_st.add_argument("--db", default=str(DEFAULT_DB))

    args = parser.parse_args(argv)
    if args.cmd == "sync":
        print(sync_workers(args.workers, args.db))
    elif args.cmd == "findings":
        for row in list_findings(args.project, args.status, args.db):
            print(f"#{row['id']} [{row['status']}] {row['severity']} {row['project']}: {row['title']}")
    elif args.cmd == "status":
        set_status(args.id, args.status, args.note, args.db)
    return 0


if __name__ == "__main__":
    sys.exit(main())
