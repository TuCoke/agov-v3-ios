"""Build Android SDK Go test binaries and run them on one USB device."""
import argparse
import os
from pathlib import Path
import subprocess
import tempfile
import uuid


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--serial", required=True)
    parser.add_argument("--ndk", type=Path, required=True)
    parser.add_argument("--libs", type=Path, help="ARM64 renderer libraries; enables ImGui pixel tests")
    parser.add_argument("packages", nargs="*")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[2]
    host = "windows-x86_64" if os.name == "nt" else "linux-x86_64"
    suffix = ".exe" if os.name == "nt" else ""
    compiler = args.ndk / "toolchains/llvm/prebuilt" / host / "bin" / ("clang" + suffix)
    if not compiler.is_file():
        parser.error(f"missing NDK compiler {compiler}")
    env = dict(os.environ, GOOS="android", GOARCH="arm64", CGO_ENABLED="1",
               CC=f'"{compiler.resolve().as_posix()}" --target=aarch64-linux-android28',
               GOWORK="off")
    sdk = root / "android/sdk"
    packages = args.packages or subprocess.check_output(
        ["go", "list", "-f", "{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}", "./..."],
        cwd=sdk, env=env, text=True).split()
    if args.libs and not args.packages:
        packages.append("gomaton.dev/sdk/console")
    if not packages:
        parser.error("no test packages")
    adb = ["adb", "-s", args.serial]
    remote = "/data/local/tmp/sdk-go-tests-" + uuid.uuid4().hex
    subprocess.run(adb + ["shell", "mkdir", remote], check=True)
    failures = []
    try:
        with tempfile.TemporaryDirectory() as tmp:
            # Script builds export AGOVRun from package main. A go test binary
            # has its own entry and must never be invoked as a Java script.
            source = Path(tmp) / "entry.c"
            source.write_text("#include <stdlib.h>\nvoid AGOVRun(void) { abort(); }\n")
            subprocess.run([compiler, "--target=aarch64-linux-android28", "-c", source,
                            "-o", "entry.o"], cwd=tmp, check=True)
            subprocess.run([compiler.with_name("llvm-ar" + suffix), "rcs",
                            "libtestentry.a", "entry.o"], cwd=tmp, check=True)
            env["CGO_LDFLAGS"] = f'"-L{Path(tmp).as_posix()}" -ltestentry'
            binary = Path(tmp) / "suite"
            tags = []
            prefix = ""
            if args.libs:
                libs = args.libs.resolve(strict=True)
                env["CGO_LDFLAGS"] += f' "-L{libs.as_posix()}"'
                env["CXX"] = env["CC"].replace("clang", "clang++")
                for name in ("libagov_script_imgui.so", "libc++_shared.so"):
                    subprocess.run(adb + ["push", str(libs / name), remote + "/"], check=True)
                prefix = f"LD_LIBRARY_PATH={remote} AGOV_IMGUI_LIB={remote}/libagov_script_imgui.so "
                tags = ["-tags=imgui_test"]
            for package in packages:
                print(f"Testing {package}", flush=True)
                try:
                    subprocess.run(["go", "test", *tags, "-c", "-o", binary, package], cwd=sdk, env=env, check=True)
                    subprocess.run(adb + ["push", str(binary), remote + "/suite"], check=True)
                    subprocess.run(adb + ["shell", "chmod", "700", remote + "/suite"], check=True)
                    subprocess.run(adb + ["shell", f"cd {remote} && TMPDIR={remote} {prefix}./suite -test.v -test.timeout=45s"], timeout=65, check=True)
                except (subprocess.CalledProcessError, subprocess.TimeoutExpired):
                    failures.append(package)
    finally:
        subprocess.run(adb + ["shell", "rm", "-r", remote], check=True)
    if failures:
        raise SystemExit("Failed: " + ", ".join(failures))


if __name__ == "__main__":
    main()
