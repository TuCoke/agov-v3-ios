"""Build an Android arm64 script against the v3 SDK without editing its project."""
import argparse
from contextlib import contextmanager
import filecmp
import hashlib
import json
import os
from pathlib import Path
import platform
import shutil
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parents[1]
SDK = ROOT / "android"
GO_SDK = SDK / "sdk"


@contextmanager
def project_stage(project):
    # A stable workspace lets Go reuse package and linker results across IDE runs.
    base = Path(os.environ.get("LOCALAPPDATA") or os.environ.get("XDG_CACHE_HOME") or Path.home() / ".cache")
    key = hashlib.sha256(os.fsencode(os.path.normcase(str(project))) + b"\0" + os.fsencode(str(ROOT))).hexdigest()[:24]
    stage = base / "agov" / "android-build" / key
    stage.mkdir(parents=True, exist_ok=True)
    with (stage / "build.lock").open("a+b") as lock:
        if os.name == "nt":
            import msvcrt
            if lock.seek(0, os.SEEK_END) == 0:
                lock.write(b"0")
                lock.flush()
            lock.seek(0)
            while True:
                try:
                    msvcrt.locking(lock.fileno(), msvcrt.LK_NBLCK, 1)
                    break
                except OSError as error:
                    if error.errno not in (13, 11, 36):
                        raise
                    time.sleep(0.2)
        else:
            import fcntl
            fcntl.flock(lock, fcntl.LOCK_EX)
        yield stage


def sync_file(source, target):
    if target.is_file() and filecmp.cmp(source, target, shallow=False):
        return
    # The output can be on a different filesystem. Publish only completed copies.
    fd, name = tempfile.mkstemp(dir=target.parent)
    os.close(fd)
    try:
        shutil.copy2(source, name)
        os.replace(name, target)
    finally:
        Path(name).unlink(missing_ok=True)


def compile_dex(stage, javac, java, android_jar, d8):
    rhino = SDK / "deps/rhino.jar"
    sources = sorted((SDK / "java").rglob("*.java"))
    digest = hashlib.sha256()
    for path in [Path(__file__), android_jar, d8, rhino, *sources]:
        digest.update(os.fsencode(str(path)) + b"\0")
        digest.update(hashlib.sha256(path.read_bytes()).digest())
    for path in [javac, java, java.parents[1] / "lib/modules", java.parents[1] / "release"]:
        if path.is_file():
            stat = path.stat()
            digest.update(repr((str(path), stat.st_size, stat.st_mtime_ns)).encode())
    for var in ("JAVA_TOOL_OPTIONS", "JDK_JAVA_OPTIONS", "JDK_JAVAC_OPTIONS", "_JAVA_OPTIONS"):
        digest.update(repr((var, os.environ.get(var))).encode())
    key = digest.hexdigest()
    stamp = stage / "dex.key"
    if stamp.is_file() and stamp.read_text() == key and (stage / "classes.dex").is_file():
        return
    with tempfile.TemporaryDirectory(dir=stage) as tmp:
        scratch = Path(tmp)
        classes = scratch / "classes"
        classes.mkdir()
        subprocess.run([javac, "--release", "8", "-encoding", "UTF-8", "-classpath", os.pathsep.join(map(str, (android_jar, rhino))), "-d", classes, *sources], check=True)
        subprocess.run([java, "-cp", d8, "com.android.tools.r8.D8", "--min-api", "28",
                        "--lib", android_jar, "--output", scratch, rhino, *sorted(classes.rglob("*.class"))], check=True)
        os.replace(scratch / "classes.dex", stage / "classes.dex")
        stamp.write_text(key)


def write_config(path, value):
    if not path.is_file() or path.read_text(encoding="utf-8") != value:
        path.write_text(value, encoding="utf-8")


def build_preview(clang, output):
    compiler = clang.with_name("clang++" + clang.suffix)
    subprocess.run([compiler, "--target=aarch64-linux-android28", "-std=c++17",
                    "-O2", "-shared", "-fPIC", "-static-libstdc++", "-Wl,-z,defs",
                    "-I", GO_SDK / "imgui", SDK / "native/preview/window.cpp",
                    "-ldl", "-lGLESv1_CM", "-o", output], check=True)


def build(project, output, ndk, jdk, android_jar, d8, libs=None, debug_cli=None):
    project, output = project.resolve(), output.resolve()
    go = os.environ.get("AGOV_GO") or "go"
    if not (project / "go.mod").is_file():
        raise SystemExit("Select the script project root containing go.mod and package main.")
    os_tag = {"Windows": "windows-x86_64", "Linux": "linux-x86_64", "Darwin": "darwin-x86_64"}[platform.system()]
    ext = ".exe" if os.name == "nt" else ""
    clang = ndk / "toolchains/llvm/prebuilt" / os_tag / "bin" / ("clang" + ext)
    javac, java = (jdk / "bin" / (name + ext) for name in ("javac", "java"))
    for path in (clang, java, javac, android_jar, d8):
        if not path.is_file():
            raise SystemExit(f"Missing toolchain component: {path}")
    output.parent.mkdir(parents=True, exist_ok=True)
    with project_stage(project) as stage:
        compile_dex(stage, javac, java, android_jar, d8)
        # Paths in the user's go.mod, including relative replaces, retain their meaning.
        quote = lambda p: json.dumps(str(p), ensure_ascii=False)
        work = stage / "go.work"
        env = dict(os.environ, GOOS="android", GOARCH="arm64", CGO_ENABLED="1", GOWORK=str(work),
                   CC=f'"{clang.resolve().as_posix()}" --target=aarch64-linux-android28')
        if libs:
            libs = libs.resolve(strict=True)
            env["CGO_LDFLAGS"] = f' "-L{libs.as_posix()}"'.strip()
        env["CXX"] = env["CC"].replace("clang.exe", "clang++.exe").replace("/clang\"", "/clang++\"")
        version = subprocess.check_output([go, "env", "GOVERSION"], text=True).strip().removeprefix("go")
        write_config(work, f"go {version}\nuse {quote(project)}\n"
                        f"replace gomaton.dev/sdk => {quote(GO_SDK)}\n")
        overlay = stage / "overlay.json"
        entry = project / "agov_generated_entry.go"
        if entry.exists():
            raise SystemExit(f"Reserved build entry already exists: {entry}")
        replacements = {str(entry): str(SDK / "export_.go")}
        project_archive = project / "resources/agov.rc"
        if project_archive.is_file():
            replacements[str(GO_SDK / "resource/autogo.rc")] = str(project_archive)
        if debug_cli:
            sources = json.loads(subprocess.check_output([go, "list", "-json", "."], cwd=project, env=env))
            files = sources.get("GoFiles", []) + sources.get("CgoFiles", [])
            debug_overlay = subprocess.check_output([debug_cli, "debug-overlay", project, stage, *files])
            replacements.update(json.loads(debug_overlay))
        write_config(overlay, json.dumps({"Replace": replacements}))
        resolved = subprocess.check_output([go, "list", "-m", "-f", "{{.Dir}}", "gomaton.dev/sdk"],
                                          cwd=project, env=env, text=True).strip()
        if Path(resolved).resolve() != GO_SDK.resolve():
            raise RuntimeError(f"Unexpected SDK module: {resolved}")
        subprocess.run([go, "build", "-trimpath", "-overlay", overlay, "-buildmode=c-shared",
                        "-o", stage / "script.so", "."], cwd=project, env=env, check=True)
        native = stage / "native"
        native.mkdir(exist_ok=True)
        selected = {"libpreview.so"}
        build_preview(clang, native / "libpreview.so")
        if libs:
            import re
            readelf = clang.with_name("llvm-readelf" + ext)
            pending = [stage / "script.so"]
            while pending:
                deps = subprocess.check_output([readelf, "-d", pending.pop()], text=True)
                for name in re.findall(r"Shared library: \[([^\]]+)\]", deps):
                    source, target = libs / name, native / name
                    if source.is_file() and name not in selected:
                        selected.add(name)
                        sync_file(source, target)
                        pending.append(target)
        for target in native.iterdir():
            if target.name not in selected:
                target.unlink()
        sync_file(SDK / "Release/launcher.go", stage / "launcher.go")
        subprocess.run([go, "build", "-trimpath", "-o", stage / "script", "launcher.go"],
                       cwd=stage, env=dict(env, GOWORK="off", CGO_ENABLED="0"), check=True)
        sync_file(stage / "script", output)
    print(f"Built {output} with {resolved}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("project", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    for name, var in (("ndk", "ANDROID_NDK_HOME"), ("jdk", "JAVA_HOME"),
                      ("android-jar", "ANDROID_JAR"), ("d8", "D8_JAR")):
        parser.add_argument("--" + name, type=Path, default=os.environ.get(var), required=not os.environ.get(var))
    parser.add_argument("--libs", type=Path, default=os.environ.get("AGOV_ANDROID_LIBS"))
    parser.add_argument("--debug-cli", type=Path)
    opts = parser.parse_args()
    build(opts.project, opts.output, opts.ndk.resolve(), opts.jdk.resolve(), opts.android_jar.resolve(), opts.d8.resolve(), opts.libs, opts.debug_cli)

