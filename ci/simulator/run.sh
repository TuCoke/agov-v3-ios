#!/usr/bin/env bash
set -euo pipefail
mkdir -p evidence
exec > >(tee evidence/simulator.log) 2>&1
command -v xcodegen >/dev/null || brew install xcodegen
xcodegen generate --spec ios/ci/simulator/project.yml
xcrun simctl list devices available -j >evidence/devices.json
udid=$(python3 - <<'PY'
import json
ds=json.load(open('evidence/devices.json'))['devices']
phones=[(tuple(map(int,k.split('iOS-')[-1].split('-'))), d['name'], d['udid'])
        for k,devices in ds.items() if '.iOS-' in k for d in devices
        if d.get('isAvailable') and d['name'].startswith('iPhone')]
print(max(phones)[-1])
PY
)
xcrun simctl boot "$udid" || xcrun simctl list devices booted | grep "$udid"
xcrun simctl bootstatus "$udid" -b
app=out/ios/Payload/AGScript.app
xcrun vtool -show-build "$app/AGScript" | tee evidence/macho.txt
grep -q IOSSIMULATOR evidence/macho.txt
codesign --force --sign - "$app"
xcrun simctl install "$udid" "$app"
collect() {
    result=$?
    trap - EXIT
    set +e
    container=$(xcrun simctl get_app_container "$udid" dev.gomaton.script data)
    if [[ -f "$container/tmp/script-console.log" ]]; then cp "$container/tmp/script-console.log" evidence/; fi
    xcrun simctl io "$udid" screenshot evidence/simulator-final.png
    xcrun simctl spawn "$udid" log show --last 5m --style compact --predicate 'process == "AGScript"' >evidence/app-system.log
    if [[ -d evidence/UI.xcresult ]]; then
        xcrun xcresulttool export attachments --path evidence/UI.xcresult --output-path evidence/screenshots
        xcrun xcresulttool get test-results tests --path evidence/UI.xcresult >evidence/tests.json
    fi
    exit "$result"
}
trap collect EXIT
container=$(xcrun simctl get_app_container "$udid" dev.gomaton.script data)
SIMCTL_CHILD_AGOV_TEST_NODES=1 xcrun simctl launch "$udid" dev.gomaton.script
for attempt in {1..30}; do
    [[ -s "$container/tmp/node-routing.txt" ]] && break
    sleep 1
done
node_result=$(cat "$container/tmp/node-routing.txt" 2>/dev/null || echo "NO RESULT")
echo "$node_result" | tee evidence/node-routing.txt
xcrun simctl terminate "$udid" dev.gomaton.script || true
sdk_failed=0
mkdir -p evidence/sdk
for suite in apkctl app console device dotocr files https hud images ime imgui motion opencv ppocr-v2 ppocr-v5 storages system uiacc utils vdisplay yolo; do
    result_path="$container/tmp/sdk-$suite.json"
    if SIMCTL_CHILD_AGOV_SDK_CASE="$suite" xcrun simctl launch "$udid" dev.gomaton.script; then
        for attempt in {1..40}; do
            [[ -s "$result_path" ]] && break
            sleep 1
        done
    fi
    if [[ -s "$result_path" ]]; then
        cp "$result_path" "evidence/sdk/$suite.json"
    else
        printf '{"case":"%s","status":"FAIL","error":"no result before deadline; see app logs"}\n' "$suite" >"evidence/sdk/$suite.json"
    fi
    cat "evidence/sdk/$suite.json"; echo
    if [[ "$suite" == app ]]; then
        python3 -c 'import json,sys; assert json.load(open(sys.argv[1]))["bundle"] == "dev.gomaton.script"' "evidence/sdk/$suite.json" || sdk_failed=1
    fi
    grep -q '"status":"PASS"' "evidence/sdk/$suite.json" || sdk_failed=1
    xcrun simctl terminate "$udid" dev.gomaton.script || true
done
if [[ -d "$container/tmp/sdk-coverage" ]]; then
    go tool covdata func -i="$container/tmp/sdk-coverage" >evidence/sdk-function-coverage.txt || sdk_failed=1
    go tool covdata percent -i="$container/tmp/sdk-coverage" >evidence/sdk-package-coverage.txt || sdk_failed=1
else
    echo "Missing SDK runtime coverage" >&2
    sdk_failed=1
fi
go run ios/ci/simulator/api_inventory.go ios/sdk > evidence/sdk-public-api.csv
python3 ios/ci/simulator/report.py evidence
cat evidence/sdk-results.md >> "$GITHUB_STEP_SUMMARY"
xcodebuild test -project ios/ci/simulator/SimulatorChecks.xcodeproj -scheme SimulatorChecks \
  -destination "platform=iOS Simulator,id=$udid" -parallel-testing-enabled NO \
  -resultBundlePath evidence/UI.xcresult -derivedDataPath "$RUNNER_TEMP/ui-derived"
[[ "$node_result" == PASS && "$sdk_failed" == 0 ]]
