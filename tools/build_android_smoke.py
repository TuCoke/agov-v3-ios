"""Build the v3 Android reference probe with Go and the NDK, from a clean staging directory."""
import argparse
import os
from pathlib import Path
import platform
import shutil
import subprocess
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parents[1]
SDK = ROOT / "third_party/autogo-reference/android/sdk"


def build(ndk, output):
    host = {"Windows": "windows-x86_64", "Linux": "linux-x86_64", "Darwin": "darwin-x86_64"}[platform.system()]
    suffix = ".exe" if os.name == "nt" else ""
    clang = ndk.resolve() / "toolchains/llvm/prebuilt" / host / "bin" / ("clang" + suffix)
    if not clang.is_file():
        raise SystemExit(f"NDK compiler missing: {clang}")
    target = "--target=aarch64-linux-android28"
    output.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=output.parent) as temp:
        stage = Path(temp)
        for src in (ROOT / "android/examples/android-smoke/main.go", SDK / "export_.go", SDK / "jni_.c"):
            shutil.copyfile(src, stage / src.name)
        module = "github.com/Dasongzi1366/AutoGo"
        (stage / "go.mod").write_text(
            f'module example.com/v3/android-smoke\n\ngo 1.25.0\n\nrequire {module} v0.0.0\n'
            f'replace {module} => "{(SDK / "AutoGo").as_posix()}"\n', encoding="utf-8")
        env = dict(os.environ, GOOS="android", GOARCH="arm64", CGO_ENABLED="1", GOWORK="off",
                   CC=f'"{clang.as_posix()}" {target}')
        subprocess.run(["go", "build", "-mod=readonly", "-trimpath", "-buildmode=c-shared",
                        "-o", "libAutoGo.so", "."], cwd=stage, env=env, check=True)
        with zipfile.ZipFile(stage / "payload.zip", "w", zipfile.ZIP_DEFLATED) as payload:
            payload.write(stage / "libAutoGo.so", "libAutoGo.so")
            payload.write(SDK / "Release/classes.dex", "classes.dex")
        size = (stage / "payload.zip").stat().st_size
        (stage / "res_.h").write_text(
            f"extern const unsigned char res_[];\n#define res_len {size}u\n", encoding="ascii")
        (stage / "payload.S").write_text(
            '.section .rodata\n.balign 16\n.global res_\nres_:\n.incbin "payload.zip"\n'
            '.section .note.GNU-stack,"",%progbits\n', encoding="ascii")
        subprocess.run([clang, target, "-O2", "-I.", SDK / "Release/main.c", "payload.S",
                        "-lm", "-llog", "-o", "android-smoke"], cwd=stage, check=True)
        os.replace(stage / "android-smoke", output)
    print(output)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ndk", type=Path, default=os.environ.get("ANDROID_NDK_HOME",
                        "D:/Program Files/OpenIDEA/android/ndk-r27c"))
    parser.add_argument("--output", type=Path, default=ROOT / "out/android-smoke")
    args = parser.parse_args()
    build(args.ndk, args.output.resolve())
