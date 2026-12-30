#!/usr/bin/env python3
"""Importa relatórios de um worker no Faraday.

Uso: faraday_import.py <worker> <arquivo> [arquivo...]
Ex.: faraday_import.py 209.94.57.228 workers/209.94.57.228/nmap.xml
"""
import os
import re
import sys

import requests

URL = os.environ.get("FARADAY_URL", "http://127.0.0.1:5985")
USER = os.environ.get("FARADAY_USER", "faraday")
PASS = os.environ.get("FARADAY_PASS", "faraday123")


def ws_name(worker):
    slug = re.sub(r"[^a-z0-9_$()+-]", "_", worker.lower()).strip("_")
    return slug or "worker"


def main(worker, files):
    s = requests.Session()
    r = s.post(f"{URL}/_api/login", json={"email": USER, "password": PASS})
    r.raise_for_status()
    csrf = r.json()["response"]["csrf_token"]
    h = {"X-CSRF-Token": csrf}
    name = ws_name(worker)
    ws = s.get(f"{URL}/_api/v3/ws").json()["rows"]
    if not any(w["name"] == name for w in ws):
        s.post(f"{URL}/_api/v3/ws", json={"name": name, "description": f"worker {worker}"}, headers=h).raise_for_status()
    for path in files:
        with open(path, "rb") as f:
            r = s.post(
                f"{URL}/_api/v3/ws/{name}/upload_report",
                files={"file": (os.path.basename(path), f)},
                data={"csrf_token": csrf},
                headers=h,
            )
        print(name, path, r.status_code, r.text[:200])


if __name__ == "__main__":
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    main(sys.argv[1], sys.argv[2:])
