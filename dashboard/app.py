#!/usr/bin/env python3
"""Minimal local dashboard for workers/<projeto>/ backed by SQLite.

Run: python3 dashboard/app.py [--host 127.0.0.1] [--port 8787]
"""

from __future__ import annotations

import argparse
import json
import mimetypes
import sqlite3
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs, unquote, urlparse

from workers_db import DEFAULT_DB, DEFAULT_WORKERS, STATUSES, connect, delete_history, normalize_status, set_status, sync_workers, update_history_note

INDEX = Path(__file__).resolve().parent / "index.html"
LOGO = Path(__file__).resolve().parent / "logo.png"
VENDOR = Path(__file__).resolve().parent / "vendor"


def _evidence_tool(relpath: str) -> str:
    """Category from standard path: evidence/<tool>/... or reports/... (root = project)."""
    parts = relpath.split("/")
    if len(parts) >= 2 and parts[0] == "evidence":
        return parts[1]
    if parts[0] == "reports":
        return "reports"
    return "project"


def _snapshot(workers: Path):
    entries = []
    if workers.is_dir():
        for p in sorted(workers.rglob("*")):
            try:
                st = p.stat()
                entries.append((p.relative_to(workers).as_posix(), st.st_mtime_ns, st.st_size, p.is_dir()))
            except OSError:
                pass
    return tuple(entries)


def watch_workers(workers: Path, db: Path, interval: float = 2.0, stop: threading.Event | None = None):
    """Background loop: auto-sync whenever workers/ changes (new project, file, edit)."""
    stop = stop or threading.Event()
    last = None
    while not stop.is_set():
        snap = _snapshot(workers)
        if snap != last:
            try:
                sync_workers(workers, db)
                last = snap
            except Exception as exc:  # keep watcher alive on transient errors
                print(f"watch sync error: {exc}")
        stop.wait(interval)


class Handler(BaseHTTPRequestHandler):
    server_version = "workers-dashboard"

    def log_message(self, fmt, *args):  # quiet access log
        pass

    def _send(self, code: int, body: bytes, ctype: str = "application/json"):
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(body)

    def _json(self, obj, code: int = 200):
        self._send(code, json.dumps(obj, ensure_ascii=False).encode("utf-8"))

    def do_GET(self):
        url = urlparse(self.path)
        if url.path == "/":
            self._send(200, INDEX.read_bytes(), "text/html; charset=utf-8")
            return
        if url.path == "/logo.png":
            self._send(200, LOGO.read_bytes(), "image/png")
            return
        if url.path.startswith("/vendor/"):
            rel = unquote(url.path[len("/vendor/"):])
            base = VENDOR.resolve()
            target = (base / rel).resolve()
            if base not in target.parents or not target.is_file():
                self._json({"error": "not found"}, 404)
                return
            ctype = mimetypes.guess_type(target.name)[0] or "application/octet-stream"
            self._send(200, target.read_bytes(), ctype)
            return
        if url.path == "/api/data":
            self._json(self._data())
            return
        if url.path == "/file":
            qs = parse_qs(url.query)
            rel = unquote(qs.get("path", [""])[0])
            project = unquote(qs.get("project", [""])[0])
            base = (Path(self.server.workers) / project).resolve()
            target = (base / rel).resolve()
            if not project or base.parent != Path(self.server.workers).resolve() or base not in target.parents and target != base:
                self._json({"error": "forbidden"}, 403)
                return
            if not target.is_file():
                self._json({"error": "not found"}, 404)
                return
            ctype = mimetypes.guess_type(target.name)[0] or "application/octet-stream"
            if target.suffix.lower() in (
                ".hdr", ".body", ".txt", ".log", ".jsonl", ".out", ".err", ".rc", ".md"
            ):
                ctype = "text/plain; charset=utf-8"
            self._send(200, target.read_bytes(), ctype)
            return
        self._json({"error": "not found"}, 404)

    def do_POST(self):
        url = urlparse(self.path)
        if url.path.startswith("/api/findings/") and url.path.endswith("/status"):
            try:
                fid = int(url.path.split("/")[3])
                length = int(self.headers.get("Content-Length", "0"))
                payload = json.loads(self.rfile.read(length) or b"{}")
                status = normalize_status(payload.get("status", ""))
                set_status(fid, status, payload.get("note"), self.server.db, bool(payload.get("note_only")))
            except (ValueError, KeyError, sqlite3.Error) as exc:
                self._json({"error": str(exc)}, 400)
                return
            self._json({"ok": True, "status": status})
            return
        if url.path.startswith("/api/history/") and url.path.endswith("/"):
            self._json({"error": "not found"}, 404)
            return
        if url.path.startswith("/api/history/"):
            try:
                hid = int(url.path.split("/")[3])
                length = int(self.headers.get("Content-Length", "0"))
                payload = json.loads(self.rfile.read(length) or b"{}")
                note = (payload.get("note") or "").strip()
                if not note:
                    raise ValueError("nota vazia")
                update_history_note(hid, note, self.server.db)
            except (ValueError, KeyError, sqlite3.Error) as exc:
                self._json({"error": str(exc)}, 400)
                return
            self._json({"ok": True})
            return
        if url.path == "/api/sync":
            self._json(sync_workers(self.server.workers, self.server.db))
            return
        self._json({"error": "not found"}, 404)

    def do_DELETE(self):
        url = urlparse(self.path)
        if url.path.startswith("/api/history/"):
            try:
                hid = int(url.path.split("/")[3])
                delete_history(hid, self.server.db)
            except (ValueError, KeyError, sqlite3.Error) as exc:
                self._json({"error": str(exc)}, 400)
                return
            self._json({"ok": True})
            return
        self._json({"error": "not found"}, 404)

    def _data(self) -> dict:
        conn = connect(self.server.db)
        try:
            projects = [dict(r) for r in conn.execute(
                "SELECT p.id, p.name, p.target, COUNT(DISTINCT f.id) AS findings, COUNT(DISTINCT fl.id) AS files "
                "FROM projects p LEFT JOIN findings f ON f.project_id = p.id "
                "LEFT JOIN files fl ON fl.project_id = p.id GROUP BY p.id ORDER BY p.name"
            )]
            findings = [dict(r) for r in conn.execute(
                "SELECT f.id, f.project_id, p.name AS project, f.title, f.severity, f.status, f.status_note, "
                "f.description, f.resolution, f.cwe, f.cvss, f.source_file, "
                "(SELECT COUNT(*) FROM files fl WHERE fl.finding_id = f.id) AS evidence_count "
                "FROM findings f JOIN projects p ON p.id = f.project_id ORDER BY f.id"
            )]
            files = []
            for r in conn.execute(
                "SELECT fl.id, fl.project_id, p.name AS project, fl.relpath, fl.kind, fl.size, fl.mtime, fl.finding_id, fl.sha256 "
                "FROM files fl JOIN projects p ON p.id = fl.project_id ORDER BY fl.relpath"
            ):
                row = dict(r)
                row["tool"] = _evidence_tool(row["relpath"])
                files.append(row)
            history = [dict(r) for r in conn.execute(
                "SELECT h.id, h.finding_id, h.from_status, h.to_status, h.note, h.changed_at "
                "FROM finding_history h ORDER BY h.id DESC"
            )]
            return {"projects": projects, "findings": findings, "files": files, "history": history, "statuses": list(STATUSES)}
        finally:
            conn.close()


def main():
    parser = argparse.ArgumentParser(description="Dashboard local para workers/ (SQLite)")
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", type=int, default=8787)
    parser.add_argument("--workers", default=str(DEFAULT_WORKERS))
    parser.add_argument("--db", default=str(DEFAULT_DB))
    args = parser.parse_args()

    sync_workers(args.workers, args.db)
    httpd = ThreadingHTTPServer((args.host, args.port), Handler)
    httpd.workers = Path(args.workers)
    httpd.db = Path(args.db)
    stop = threading.Event()
    threading.Thread(target=watch_workers, args=(httpd.workers, httpd.db, 2.0, stop), daemon=True).start()
    print(f"dashboard em http://{args.host}:{args.port} (auto-sync ativo)")
    try:
        httpd.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        stop.set()


if __name__ == "__main__":
    main()
