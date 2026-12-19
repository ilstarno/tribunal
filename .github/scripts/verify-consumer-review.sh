# Project: Tribunal contributors
# Author: Indrit Zeqiri

set -euo pipefail
smoke=$(mktemp -d)
trap 'rm -rf -- "$smoke"' EXIT
python3 - "$smoke/review.sh" <<'PY'
from pathlib import Path
import re
import sys

source = Path("examples/tribunal-review.yml").read_text(encoding="utf-8")
if re.findall(r"^ *permissions:.*\n( *)contents: (.*)$", source, re.M) != [("  ", "read")]:
    raise SystemExit("consumer permissions must be read-only")
actions = re.findall(r"^ *uses: ([^@\s]+)@([0-9a-f]{40})$", source, re.M)
if [name for name, _ in actions] != ["actions/checkout", "actions/checkout", "actions/setup-go"]:
    raise SystemExit("unexpected consumer workflow actions")
lines = source.splitlines()
if "  pull_request:" not in lines or "  pull_request_target:" in lines:
    raise SystemExit("unexpected consumer workflow trigger")
if sum(line.lstrip().startswith("uses:") for line in lines) != len(actions):
    raise SystemExit("all consumer actions must be pinned")
for setting, count in (
    ("          path: project", 1),
    ("          path: tribunal-source", 1),
    ("          persist-credentials: false", 2),
    ("      GOPROXY: 'off'", 1),
    ("      GOSUMDB: 'off'", 1),
):
    if lines.count(setting) != count:
        raise SystemExit(f"unexpected consumer setting: {setting.strip()}")

heading = "      - name: Build and review\n"
prefix = (
    "        working-directory: tribunal-source\n"
    "        env:\n"
    "          TRIBUNAL_MAX_CANDIDATES: ${{ vars.TRIBUNAL_MAX_CANDIDATES }}\n"
    "        run: |\n"
)
if source.count(heading) != 1:
    raise SystemExit("expected exactly one Build and review step")
block = source.split(heading, 1)[1]
if not block.startswith(prefix):
    raise SystemExit("unexpected consumer run step layout")
body = block.removeprefix(prefix).splitlines()
if not body or any(line and not line.startswith("          ") for line in body):
    raise SystemExit("consumer review must be the final example step")
shell_lines = [line[10:] for line in body]
if 'cmp "$output/report.json" "$output/replayed.json"' not in shell_lines:
    raise SystemExit("consumer workflow must compare replay output")
Path(sys.argv[1]).write_text("\n".join(shell_lines) + "\n", encoding="utf-8")
PY

export GITHUB_WORKSPACE="$smoke/workspace with spaces"
export RUNNER_TEMP="$smoke/runner temp"
export GITHUB_STEP_SUMMARY="$smoke/summary"
export GOENV=off GOWORK=off GOPROXY=off GOSUMDB=off
export TRIBUNAL_TEST_EXECUTED="$smoke/executed"
project="$GITHUB_WORKSPACE/project"
mkdir -p "$project" "$RUNNER_TEMP"
printf '%s\n' 'module example.test/consumer' 'go 1.27' > "$project/go.mod"
cat > "$smoke/source.go" <<'GO'
package main

import "os"

func main() {
	if err := os.WriteFile(os.Getenv("TRIBUNAL_TEST_EXECUTED"), []byte("ran"), 0600); err != nil {
		panic(err)
	}
}
GO
cp "$smoke/source.go" "$project/main.go"
cp "$project/go.mod" "$smoke/go.mod"
unset TRIBUNAL_MAX_CANDIDATES
bash "$smoke/review.sh"
cmp "$smoke/source.go" "$project/main.go"
cmp "$smoke/go.mod" "$project/go.mod"
test ! -e "$TRIBUNAL_TEST_EXECUTED"
test -z "$(find "$RUNNER_TEMP" -mindepth 1 -print -quit)"
printf '%s\n' 'Tribunal recorded **0** review candidates. They are not confirmed vulnerabilities.' | cmp - "$GITHUB_STEP_SUMMARY"

cat > "$smoke/prototype.go" <<'GO'
package main

import "net/http"

var prototype = &http.Server{}
GO
cp "$smoke/prototype.go" "$project/prototype.go"

check_gate() {
  local budget=$1 expected=$2 status=0
  rm "$GITHUB_STEP_SUMMARY"
  TRIBUNAL_MAX_CANDIDATES="$budget" bash "$smoke/review.sh" || status=$?
  if [[ "$status" != "$expected" ]]; then
    printf 'Expected candidate-gate status %s, got %s\n' "$expected" "$status" >&2
    exit 1
  fi
  printf '%s\n' 'Tribunal recorded **1** review candidates. They are not confirmed vulnerabilities.' | cmp - "$GITHUB_STEP_SUMMARY"
  cmp "$smoke/prototype.go" "$project/prototype.go"
  test ! -e "$TRIBUNAL_TEST_EXECUTED"
  test -z "$(find "$RUNNER_TEMP" -mindepth 1 -print -quit)"
}

check_gate '' 0
check_gate 1 0
check_gate 0 4
check_gate invalid 2

mv "$project" "$smoke/original project"
rm "$GITHUB_STEP_SUMMARY"
if bash "$smoke/review.sh"; then
  printf '%s\n' 'Missing consumer checkout unexpectedly passed' >&2
  exit 1
fi
test ! -e "$GITHUB_STEP_SUMMARY"
test -z "$(find "$RUNNER_TEMP" -mindepth 1 -print -quit)"
