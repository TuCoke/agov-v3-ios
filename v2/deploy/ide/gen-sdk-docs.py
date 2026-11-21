"""从公开壳（agov-sdk）生成侧边栏文档数据 data.json。

用法：
    python gen-sdk-docs.py --sdk E:\\Code\\agov-sdk --out ...\\plugins\\agov-docs\\web\\data.json
"""
import argparse, json, os, re, io

FUNC_RE = re.compile(r"^func\s+([A-Z][A-Za-z0-9_]*)\s*(\([^)]*\))?\s*([^{]*)\{?")


def parse_file(path):
    """返回 (funcs, package_doc)。funcs: [(name, sig, doc)]"""
    try:
        text = io.open(path, encoding="utf-8", errors="replace").read()
    except Exception:
        return [], ""
    lines = text.split("\n")
    funcs = []
    pkg_doc = []
    comment = []
    for line in lines:
        s = line.rstrip()
        if s.startswith("//"):
            c = s[2:].strip()
            if c and not c.startswith("agov:"):
                comment.append(c)
            continue
        m = FUNC_RE.match(s)
        if m and m.group(1):
            name = m.group(1)
            params = (m.group(2) or "").strip()
            rest = (m.group(3) or "").strip().rstrip("{").strip()
            sig = "func %s%s%s" % (name, params, (" " + rest) if rest else "")
            doc = "\n".join(comment).strip()
            funcs.append((name, sig, doc))
            comment = []
            continue
        # package 注释
        if s.startswith("package ") and not pkg_doc and comment:
            pkg_doc = comment[:]
        if s.strip() == "":
            comment = []
        else:
            comment = []
    return funcs, "\n".join(pkg_doc)


def first_line(doc):
    """取第一行有意义的说明：跳过 //agov:shared 这类标记，优先 Package 行。"""
    lines = [ln.strip() for ln in doc.split("\n") if ln.strip()]
    lines = [ln for ln in lines if not ln.startswith("agov:")]
    for ln in lines:
        if ln.startswith("Package "):
            return ln
    return lines[0] if lines else ""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--sdk", required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()

    packages = []
    for entry in sorted(os.listdir(args.sdk)):
        d = os.path.join(args.sdk, entry)
        if not os.path.isdir(d) or entry in ("internal", "examples"):
            continue
        funcs = {}
        pkg_doc = ""
        for f in sorted(os.listdir(d)):
            if not f.endswith(".go") or f.endswith("_test.go"):
                continue
            fs, pd = parse_file(os.path.join(d, f))
            if pd and not pkg_doc:
                pkg_doc = pd
            for name, sig, doc in fs:
                if name not in funcs or (doc and not funcs[name][2]):
                    funcs[name] = (name, sig, doc)
        if not funcs and not pkg_doc:
            continue
        methods = []
        for name in sorted(funcs):
            sig, doc = funcs[name][1], funcs[name][2]
            methods.append({
                "name": name,
                "sig": sig,
                "doc": doc,
                "summary": first_line(doc),
            })
        packages.append({
            "name": entry,
            "doc": pkg_doc,
            "summary": first_line(pkg_doc),
            "count": len(methods),
            "methods": methods,
        })

    data = {"packages": packages}
    os.makedirs(os.path.dirname(args.out), exist_ok=True)
    io.open(args.out, "w", encoding="utf-8", newline="\n").write(
        json.dumps(data, ensure_ascii=False, indent=1))

    total = sum(p["count"] for p in packages)
    print("packages=%d methods=%d -> %s" % (len(packages), total, args.out))
    for p in packages:
        print("  %-10s %3d  %s" % (p["name"], p["count"], p["summary"][:40]))


if __name__ == "__main__":
    main()
