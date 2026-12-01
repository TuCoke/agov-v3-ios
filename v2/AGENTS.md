# Android SDK maintenance

- Maintain the public `gomaton.dev/sdk` implementation under `sdk/script`. Keep Android framework bridge source under `sdk/utils`.
- Treat `sdk/stub` as generated output. Run `go run .` from `apps/sdk/generators/stubgen` with `GOWORK=off` after changing public declarations. Verify with `go run . -check`.
- Keep SDK source out of `apps/sdk` and IDE templates. Build and packaging scripts must reference the canonical module and generated stub.
- Preserve the cloud Agent's `autogov1/v2/sdk/...` import contracts. Verify the script build and cloud Agent separately when changing shared components.
