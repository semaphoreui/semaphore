#!/usr/bin/env python3
"""A stand-in for galaxy.ansible.com, for tests/e2e/galaxy-server.md.

Serves the collection archives (<namespace>-<name>-<version>.tar.gz) of a folder over the Galaxy v3 API on
the loopback interface. While the file "down" is in that folder, every request is answered with 503.

Usage: galaxy_upstream.py <folder> <port>
"""
import hashlib
import json
import sys
import tarfile
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

folder = Path(sys.argv[1])


class Handler(BaseHTTPRequestHandler):
    def answer(self, status, body, content_type="application/json"):
        self.send_response(status)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if (folder / "down").exists():
            return self.answer(503, b"<html>Application is not available</html>", "text/html")

        archives = {p.name: p for p in folder.glob("*.tar.gz")}
        parts = self.path.split("?")[0].strip("/").split("/")
        if parts == ["api"]:
            return self.answer(200, b'{"available_versions": {"v3": "v3/"}}')
        if parts[0] == "files" and parts[-1] in archives:
            return self.answer(200, archives[parts[-1]].read_bytes(), "application/gzip")
        if parts[:3] == ["api", "v3", "collections"] and parts[5:6] == ["versions"]:
            prefix = f"{parts[3]}-{parts[4]}-"
            if len(parts) == 6:
                versions = [n[len(prefix):-len(".tar.gz")] for n in archives if n.startswith(prefix)]
                if versions:
                    data = [{"version": v, "requires_ansible": ">=2.9"} for v in versions]
                    return self.answer(200, json.dumps({"links": {"next": None}, "data": data}).encode())
            elif (name := f"{prefix}{parts[6]}.tar.gz") in archives:
                content = archives[name].read_bytes()
                with tarfile.open(archives[name]) as tar:
                    info = json.load(tar.extractfile("MANIFEST.json"))["collection_info"]
                return self.answer(200, json.dumps({
                    "version": info["version"],
                    "requires_ansible": ">=2.9",
                    "download_url": f"/files/{name}",
                    "artifact": {"filename": name, "sha256": hashlib.sha256(content).hexdigest(), "size": len(content)},
                    "metadata": {"dependencies": info["dependencies"]},
                }).encode())
        return self.answer(404, b"{}")


ThreadingHTTPServer(("127.0.0.1", int(sys.argv[2])), Handler).serve_forever()
