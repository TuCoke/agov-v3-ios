# Android APK Host Shell (`dev.agov.host`)

Gradle host shell for packaging standalone `gomaton.dev/sdk` scripts into Android APKs (`agov build -t apk[...]`).

## Responsibilities
- **Activation**: Root (`com.github.topjohnwu.libsu:core`) + Shizuku (`dev.rikka.shizuku:api`) + Wireless ADB pairing.
- **Control Bridge**: Local HTTP/JSON server on `127.0.0.1:8989` (`apkctl` protocol: `/health`, `/lifecycle`, `/webview`, `/ime`).
- **UI**: Floating control ball (pause/resume/stop), embedded WebView for `webui/`, custom IME service for reliable Unicode input, optional Rhino engine host.
- **Packaging**: `agov build -t apk` patches `AndroidManifest.xml`, swaps `ic_launcher`, prunes unused `.so` via ELF `DT_NEEDED`, runs `zipalign`, and applies APK v1/v2 signature.
