#!/usr/bin/env python3
"""Runnable self-check for dashboard/workers_db.py (assert-based, no framework)."""

import sqlite3
import tempfile
from pathlib import Path

from workers_db import connect, delete_history, list_findings, set_status, sync_workers, update_history_note

with tempfile.TemporaryDirectory() as tmp:
    tmp = Path(tmp)
    w = tmp / "workers" / "example.test"
    (w / "01-recon").mkdir(parents=True)
    (w / "01-recon" / "recon.txt").write_text("evidência recon")
    (w / "RELATORIO.md").write_text(
        "# Relatório\n\n## Achados\n\n"
        "### Médio — XSS em parâmetro\nDesc com evidência `recon.txt`. CWE-79 CVSS: 6.1\n\n"
        "### Informativo — versão exposta\nDetalhe.\n\n"
        "## Outra seção\nignorar\n"
    )
    db = tmp / "workers.db"

    s1 = sync_workers(tmp / "workers", db)
    assert s1 == {"projects": 1, "findings": 2, "files": 2}, s1

    conn = connect(db)
    findings = conn.execute("SELECT id, title, severity, status, cwe, cvss FROM findings ORDER BY id").fetchall()
    assert len(findings) == 2
    assert findings[0]["severity"] == "medium" and findings[0]["cwe"] == "CWE-79" and findings[0]["cvss"] == 6.1
    assert findings[1]["severity"] == "info"
    files = conn.execute("SELECT relpath, kind, finding_id, sha256 FROM files ORDER BY relpath").fetchall()
    assert [f["relpath"] for f in files] == ["01-recon/recon.txt", "RELATORIO.md"]
    assert files[0]["finding_id"] == findings[0]["id"]
    conn.close()

    fid = findings[0]["id"]
    set_status(fid, "close", "corrigido", db)
    set_status(fid, "risk-acepto", None, db)
    set_status(fid, "re-open", None, db)
    assert list_findings("example.test", "re-opened", db)[0]["id"] == fid

    # re-sync preserves status and history
    sync_workers(tmp / "workers", db)
    assert list_findings("example.test", "re-opened", db)[0]["status"] == "re-opened"
    conn = connect(db)
    hist = conn.execute("SELECT from_status, to_status FROM finding_history ORDER BY id").fetchall()
    assert [(h["from_status"], h["to_status"]) for h in hist] == [
        ("open", "closed"), ("closed", "risk-accepted"), ("risk-accepted", "re-opened"),
    ]
    # deleted evidence removed
    (w / "01-recon" / "recon.txt").unlink()
    sync_workers(tmp / "workers", db)
    assert conn.execute("SELECT COUNT(*) FROM files WHERE relpath = '01-recon/recon.txt'").fetchone()[0] == 0
    conn.close()

with tempfile.TemporaryDirectory() as tmp:
    tmp = Path(tmp)
    w = tmp / "workers" / "json.test"
    (w / "ev").mkdir(parents=True)
    (w / "ev" / "a.txt").write_text("prova")
    (w / "findings.json").write_text(
        '{"findings":[{"title":"JSON finding","severity":"high","status":"closed",'
        '"cwe":"CWE-89","cvss":8.1,"description":"desc","resolution":"corrigido",'
        '"status_note":"ok","evidence":["ev/a.txt"]}]}'
    )
    db = tmp / "workers.db"
    stats = sync_workers(tmp / "workers", db)
    assert stats == {"projects": 1, "findings": 1, "files": 2}, stats
    conn = connect(db)
    f = conn.execute("SELECT id, status, resolution, source_file FROM findings").fetchone()
    assert f["status"] == "closed" and f["resolution"] == "corrigido" and f["source_file"] == "findings.json"
    ev = conn.execute("SELECT finding_id FROM files WHERE relpath = 'ev/a.txt'").fetchone()
    assert ev["finding_id"] == f["id"]
    conn.close()
    # manual status survives re-sync
    set_status(f["id"], "open", "reaberto", db)
    set_status(f["id"], "open", "nota nova", db)
    conn = connect(db)
    assert conn.execute("SELECT status, status_note FROM findings WHERE id = ?", (f["id"],)).fetchone()["status_note"] == "nota nova"
    last_hist = conn.execute("SELECT from_status, to_status, note FROM finding_history WHERE finding_id = ? ORDER BY id DESC LIMIT 1", (f["id"],)).fetchone()
    assert (last_hist["from_status"], last_hist["to_status"], last_hist["note"]) == ("open", "open", "nota nova")
    cnt = conn.execute("SELECT COUNT(*) FROM finding_history WHERE finding_id = ?", (f["id"],)).fetchone()[0]
    set_status(f["id"], "open", "nota nova", db, force_note=True)
    assert connect(db).execute("SELECT COUNT(*) FROM finding_history WHERE finding_id = ?", (f["id"],)).fetchone()[0] == cnt + 1
    hid = conn.execute("SELECT id FROM finding_history WHERE finding_id = ? ORDER BY id DESC LIMIT 1", (f["id"],)).fetchone()[0]
    update_history_note(hid, "nota editada", db)
    assert connect(db).execute("SELECT note FROM finding_history WHERE id = ?", (hid,)).fetchone()[0] == "nota editada"
    delete_history(hid, db)
    assert connect(db).execute("SELECT COUNT(*) FROM finding_history WHERE id = ?", (hid,)).fetchone()[0] == 0
    conn.close()
    sync_workers(tmp / "workers", db)
    assert list_findings("json.test", "open", db)[0]["id"] == f["id"]

print("ok")
