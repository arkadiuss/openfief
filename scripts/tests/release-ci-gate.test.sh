#!/usr/bin/env bash
# A release starts only from a commit whose CI run on main finished green (docs/dev/pipeline.md#releases; kibi:
# TEST-tooling-release-ci-gate). Runs scripts/release-ci-gate.sh against a fake gh, and reads release.yml: the plan
# job runs it before anything is published, with actions: read, and no input skips it. Needs gojq on PATH; offline.
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
failures=0
cases=0
sha=0123456789012345678901234567890123456789
release="$root/.github/workflows/release.yml"

# check records one case: $2 is yes when it held.
check() {
  cases=$((cases + 1))
  if [ "$2" != yes ]; then
    echo "FAIL: $1" >&2
    failures=$((failures + 1))
  fi
}

# The fake gh logs its arguments and prints $work/answer, or fails when there is none.
mkdir "$work/bin"
cat >"$work/bin/gh" <<'GH'
#!/usr/bin/env bash
echo "$*" >>"$FAKE_LOG"
[ -f "$FAKE_ANSWER" ] || { echo "gh: HTTP 502" >&2; exit 1; }
cat "$FAKE_ANSWER"
GH
chmod +x "$work/bin/gh"

# run NUMBER EVENT STATUS CONCLUSION [SHA [BRANCH]] prints one workflow run.
run() {
  local conclusion="\"$4\""
  [ "$4" = null ] && conclusion=null
  printf '{"run_number":%s,"event":"%s","status":"%s","conclusion":%s,"head_sha":"%s","head_branch":"%s","html_url":"https://example.invalid/%s"}' \
    "$1" "$2" "$3" "$conclusion" "${5:-$sha}" "${6:-main}" "$1"
}

answer() {
  local IFS=,
  printf '{"workflow_runs":[%s]}' "$*" >"$work/answer"
}

# gate WANT NAME SAYS runs the script and checks that it passes (WANT pass) or stops (WANT stop) and says SAYS.
gate() {
  local got=pass
  : >"$work/log"
  FAKE_LOG="$work/log" FAKE_ANSWER="$work/answer" PATH="$work/bin:$PATH" \
    bash "$root/scripts/release-ci-gate.sh" owner/repo "$sha" >"$work/out" 2>&1 || got=stop
  if [ "$got" = "$1" ] && grep -qF -- "$3" "$work/out"; then
    check "$2" yes
  else
    check "$2 (got $got: $(cat "$work/out"))" no
  fi
}

answer "$(run 7 push completed success)"
gate pass "a green run of the commit lets the release go on" "finished green"
check "it asks for ci.yml's runs of the commit on main" \
  "$(grep -qF "api repos/owner/repo/actions/workflows/ci.yml/runs?head_sha=$sha&branch=main" "$work/log" && echo yes || echo no)"
answer "$(run 7 workflow_dispatch completed success)"
gate pass "a run started by hand counts" "finished green"
answer
gate stop "no run stops it" "has no run"
answer "$(run 7 pull_request completed success)"
gate stop "a pull request's run doesn't count" "has no run"
answer "$(run 7 push completed success 1111111111111111111111111111111111111111)"
gate stop "another commit's run doesn't count" "has no run"
answer "$(run 7 push completed success "$sha" other)"
gate stop "another branch's run doesn't count" "has no run"
answer "$(run 7 push in_progress null)"
gate stop "a run that hasn't ended stops it" "hasn't finished"
answer "$(run 7 push queued null)"
gate stop "a queued run stops it" "hasn't finished"
answer "$(run 7 push completed failure)"
gate stop "a failed run stops it" "finished failure"
answer "$(run 7 push completed cancelled)"
gate stop "a cancelled run stops it" "finished cancelled"
answer "$(run 7 push completed success)" "$(run 8 workflow_dispatch completed failure)"
gate stop "the newest run decides, not an earlier green one" "finished failure"
rm "$work/answer"
gate stop "an API that can't be read stops it" "can't be read"
echo '<html>oops</html>' >"$work/answer"
gate stop "an answer that isn't JSON stops it" "can't be parsed"
echo '{"message":"Not Found"}' >"$work/answer"
gate stop "an answer without runs stops it" "can't be parsed"
: >"$work/answer"
gate stop "an empty answer stops it" "release:"

# yes_if prints yes when the gojq filter $1 is true for release.yml.
yes_if() {
  if [ "$(gojq -r --yaml-input "$1" "$release")" = true ]; then echo yes; else echo no; fi
}

step='.jobs.plan.steps[] | select(.run // "" | startswith("task release:ci:check"))'
check "the plan job runs the gate, whose failure stops every job that needs it" "$(yes_if "[$step] | length == 1")"
check "only a dry run, which publishes nothing, skips it" "$(yes_if "$step | .if == \"\${{ !inputs.dry_run }}\"")"
check "it can't fail softly" "$(yes_if "$step | has(\"continue-on-error\") | not")"
check "it checks the commit the release starts from" "$(yes_if "$step | .env.COMMIT == \"\${{ github.sha }}\"")"
check "the plan job may read runs and contents, no more" "$(yes_if '.jobs.plan.permissions == {"contents":"read","actions":"read"}')"
check "every job that publishes needs the plan job" \
  "$(yes_if '[.jobs | to_entries[] | select(.key != "plan") | .value.needs | [.] | flatten | index("plan") != null or . == ["plan"]] | all')"

echo "release-ci-gate.test.sh: $cases cases, $failures failed"
[ "$failures" -eq 0 ]
