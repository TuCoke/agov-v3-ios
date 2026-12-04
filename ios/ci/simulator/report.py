import csv
import json
import re
import sys
from collections import Counter
from pathlib import Path

out = Path(sys.argv[1])
coverage = {}
raw = out / "sdk-function-coverage.txt"
for line in raw.read_text().splitlines() if raw.exists() else []:
    match = re.match(r"^\s*(.+?\.go):(\d+):?\s+\S+\s+([\d.]+)%", line)
    if match:
        coverage[match.group(1), match.group(2)] = float(match.group(3))
counts = Counter()
with (out / "sdk-public-api.csv").open() as inventory, (out / "sdk-api-results.csv").open("w", newline="") as target:
    writer = csv.writer(target)
    writer.writerow(["package","api","statement_coverage_percent","runtime_evidence"])
    for row in csv.DictReader(inventory):
        percentage = coverage.get((row["file"], row["line"]))
        state = "executed" if percentage is not None and percentage > 0 else "no execution recorded"
        writer.writerow([row["package"],row["api"],percentage,state])
        counts[state] += 1
results = [json.loads(p.read_text()) for p in sorted((out / "sdk").glob("*.json"))]
lines = ["# iOS SDK simulator results", "", "| Case | Status | Detail |", "|---|---|---|"]
for result in results:
    detail = result.get("error", "") or result.get("coverageError", "")
    lines.append("| {} | {} | {} |".format(result["case"],result["status"],detail.replace("|", "/")))
lines += ["", f"Public function/method bodies with recorded execution: {counts['executed']}.",
          f"No execution recorded: {counts['no execution recorded']}.",
          "Execution counts include internal calls. A hit alone is not a behavioral assertion.",
          "See sdk-api-results.csv for individual functions. Generated ImGui bindings are included.",
          "The simulator cannot establish physical-device system permissions, battery, radios, or real cross-app control."]
(out / "sdk-results.md").write_text("\n".join(lines)+"\n")
