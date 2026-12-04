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
xcodebuild test -project ios/ci/simulator/SimulatorChecks.xcodeproj -scheme SimulatorChecks \
  -destination "platform=iOS Simulator,id=$udid" -parallel-testing-enabled NO \
  -resultBundlePath evidence/UI.xcresult -derivedDataPath "$RUNNER_TEMP/ui-derived"
[[ "$node_result" == PASS ]]
