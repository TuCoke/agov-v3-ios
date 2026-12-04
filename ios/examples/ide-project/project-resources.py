from pathlib import Path
import hashlib
import http.server
import ipaddress
import json
import os
import re
import secrets
import socket
import sys
import tempfile
import time
import zipfile

ROOT = Path(__file__).resolve().parent


def pack(output):
    source = ROOT / "resources"
    if not source.is_dir():
        raise SystemExit("Missing project resources/")
    output.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=output.parent, delete=False) as f:
        temp = Path(f.name)
    try:
        files = sorted(item for item in source.rglob("*") if item.is_file() and ".git" not in item.relative_to(source).parts)
        if len(files) > 10000 or sum(item.stat().st_size for item in files) > 64 << 20:
            raise SystemExit("Resource snapshot exceeds 10000 files or 64 MiB")
        with zipfile.ZipFile(temp, "w", zipfile.ZIP_DEFLATED) as archive:
            for item in files:
                name = item.relative_to(source)
                if not item.resolve().is_relative_to(source.resolve()):
                    raise SystemExit(f"Resource outside project: {name}")
                archive.write(item, name.as_posix())
        if temp.stat().st_size > 64 << 20:
            raise SystemExit("Compressed resources exceed 64 MiB")
        os.replace(temp, output)
    finally:
        temp.unlink(missing_ok=True)

def serve(address, snapshot):
    if not address:
        for ip in socket.gethostbyname_ex(socket.gethostname())[2]:
            if ipaddress.ip_address(ip).is_private and not ipaddress.ip_address(ip).is_loopback:
                address = ip
                break
    if not address or not ipaddress.ip_address(address).is_private:
        raise SystemExit("Pass -BindAddress with this computer's LAN IPv4 address")
    data = snapshot.read_bytes()
    path = "/" + secrets.token_urlsafe(18)
    class Handler(http.server.BaseHTTPRequestHandler):
        def log_message(self, *args): pass
        def do_GET(self):
            if self.path != path:
                self.send_error(404)
                return
            self.send_response(200)
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)
            self.server.sent = True
    class ResourceServer(http.server.HTTPServer):
        def get_request(self):
            conn, client = super().get_request()
            conn.settimeout(10)
            return conn, client
    with ResourceServer((address, 0), Handler) as server:
        server.sent = False
        server.timeout = 1
        print(f"http://{address}:{server.server_port}{path}#{hashlib.sha256(data).hexdigest()}", flush=True)
        print("Paste this link into Sync Resources on iPhone. Expires in 5 minutes.", flush=True)
        deadline = time.monotonic() + 300
        while not server.sent and time.monotonic() < deadline:
            server.handle_request()
        if not server.sent:
            raise SystemExit("No download before deadline")
        print("Snapshot transferred. Check the import result on iPhone.")

def settings(cc,cxx):
    dest=ROOT/".openidea/settings.toml"
    dest.parent.mkdir(exist_ok=True)
    current=dest.read_text(encoding="utf-8-sig") if dest.exists() else ""
    for section,values in (("languages.go.buildTags",{"os":"ios","arch":"arm64","cgo":"1"}),("languages.go.modules.env",{"CC":cc,"CXX":cxx})):
        pattern=r"(?ms)^\["+re.escape(section)+r"\][^\n]*\n(.*?)(?=^\[|\Z)"
        match=re.search(pattern,current)
        body=match.group(1) if match else ""
        for key,value in values.items():
            body=re.sub(r"(?m)^"+key+r"\s*=.*\n?", "",body)
            body=body.rstrip()+"\n"+key+" = "+json.dumps(value,ensure_ascii=False)+"\n"
        replacement="["+section+"]\n"+body.lstrip("\n")
        current=current[:match.start()]+replacement+current[match.end():] if match else current.rstrip()+"\n"+replacement
    dest.write_text(current.lstrip("\n"),encoding="utf8")

if __name__ == "__main__":
    if sys.argv[1]=="settings":
        settings(os.environ["AGOV_EDITOR_CC"],os.environ["AGOV_EDITOR_CXX"])
    else:
        directory = "resource-sync" if sys.argv[1] == "serve" else "ios"
        snapshot = ROOT / "build" / directory / "project.rc"
        pack(snapshot)
        if sys.argv[1]=="serve":
            serve(sys.argv[2] if len(sys.argv)>2 else None, snapshot)
