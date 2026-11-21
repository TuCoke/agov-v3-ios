#!/usr/bin/env python3
"""生成 Go 离线模块代理（file://），让便携 IDE 断网也能 go get 我们的 SDK。

用法:
    python make-goproxy.py --sdk E:\\Code\\agov-sdk --out E:\\Code\\AutoAgentIDE-portable\\cache\\goproxy \\
        --module github.com/TuCoke/agov-sdk --version v0.1.0

生成的目录结构符合 Go module proxy 协议:
    <out>/<escaped-module>/@v/{list,vX.Y.Z.info,vX.Y.Z.mod,vX.Y.Z.zip,vX.Y.Z.ziphash}
IDE 里设置:
    GOPROXY=file:///<out>,off
    GOSUMDB=off
"""
import argparse, hashlib, io, json, os, shutil, zipfile


def escape(path: str) -> str:
    out = []
    for ch in path:
        out.append("!" + ch.lower() if ch.isupper() else ch)
    return "".join(out)


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--sdk", required=True, help="SDK 源码目录（含 go.mod）")
    ap.add_argument("--out", required=True, help="代理输出目录")
    ap.add_argument("--module", required=True, help="模块路径，如 github.com/TuCoke/agov-sdk")
    ap.add_argument("--version", required=True, help="版本，如 v0.1.0")
    ap.add_argument("--time", default="2026-01-01T00:00:00Z", help=".info 里的时间")
    args = ap.parse_args()

    vdir = os.path.join(args.out, escape(args.module), "@v")
    os.makedirs(vdir, exist_ok=True)

    io.open(os.path.join(vdir, args.version + ".info"), "w", encoding="utf-8").write(
        json.dumps({"Version": args.version, "Time": args.time})
    )
    shutil.copyfile(os.path.join(args.sdk, "go.mod"), os.path.join(vdir, args.version + ".mod"))

    zpath = os.path.join(vdir, args.version + ".zip")
    if os.path.exists(zpath):
        os.remove(zpath)
    with zipfile.ZipFile(zpath, "w", zipfile.ZIP_DEFLATED) as z:
        for root, dirs, files in os.walk(args.sdk):
            dirs[:] = [d for d in dirs if d not in (".git", "node_modules")]
            for f in files:
                full = os.path.join(root, f)
                rel = os.path.relpath(full, args.sdk).replace("\\", "/")
                z.write(full, "%s@%s/%s" % (args.module, args.version, rel))

    zh = hashlib.sha256(io.open(zpath, "rb").read()).hexdigest()
    io.open(os.path.join(vdir, args.version + ".ziphash"), "w", encoding="utf-8").write(zh)
    io.open(os.path.join(vdir, "list"), "w", encoding="utf-8").write(args.version + "\n")

    print("OK", os.path.join(args.out, escape(args.module), "@v"))
    for f in sorted(os.listdir(vdir)):
        print("  %-18s %8d bytes" % (f, os.path.getsize(os.path.join(vdir, f))))


if __name__ == "__main__":
    main()
