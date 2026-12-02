"""Prepare a v3 payload in a new staging directory for the Windows portable IDE."""
import argparse
import os
from pathlib import Path
import shutil
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]


def build(stage, jdk, android_jar, d8, go, ndk):
    stage.mkdir(parents=True, exist_ok=False)
    runtime = stage / "v3"
    sdk = runtime / "android/sdk"
    for name in ("sdk", "java", "native", "Release", "deps"):
        shutil.copytree(ROOT / "android" / name, runtime / "android" / name)
    shutil.copy2(ROOT / "android/export_.go", runtime / "android")
    (runtime / "tools").mkdir()
    shutil.copy2(ROOT / "tools/build_android.py", runtime / "tools")
    (runtime / "jars").mkdir()
    for source, name in ((android_jar, "android.jar"), (d8, "d8.jar")):
        shutil.copy2(source, runtime / "jars" / name)
    shutil.copytree(jdk, runtime / "jdk")
    py = Path(sys.base_prefix)
    dst = runtime / "python"
    dst.mkdir()
    for name in ("python.exe", "LICENSE.txt"):
        shutil.copy2(py / name, dst)
    for dll in py.glob("*.dll"):
        shutil.copy2(dll, dst)
    for name in ("DLLs", "Lib"):
        shutil.copytree(py / name, dst / name, ignore=shutil.ignore_patterns("site-packages", "__pycache__", "test", "tests"))
    cc = ndk / "toolchains/llvm/prebuilt/windows-x86_64/bin/clang.exe"
    env = dict(os.environ, GOOS="android", GOARCH="arm64", CGO_ENABLED="1", GOWORK="off",
               CC=f'"{cc.as_posix()}" --target=aarch64-linux-android28',
               CXX=f'"{cc.with_name("clang++.exe").as_posix()}" --target=aarch64-linux-android28')
    subprocess.run([go, "build", "./..."], cwd=sdk, env=env, check=True)
    # The project-facing SDK mirrors the documented Android public package files.
    # Device builds use the separately bundled android/sdk implementation.
    stub = runtime / "stub"
    shutil.copytree(ROOT / "android/ide-sdk", stub)
    host = dict(os.environ, GOWORK="off", GOOS="windows", GOARCH="amd64", CGO_ENABLED="0")
    subprocess.run([go, "build", "./..."], cwd=stub, env=host, check=True)
    subprocess.run([go, "build", "-trimpath", "-o", stage / "agov.exe", "."], cwd=ROOT / "tools/agov", env=host, check=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for opt in ("stage", "jdk", "android-jar", "d8", "go", "ndk"):
        parser.add_argument("--" + opt, required=True, type=Path)
    args = parser.parse_args()
    build(*(p.resolve(strict=k != "stage") for k, p in vars(args).items()))
