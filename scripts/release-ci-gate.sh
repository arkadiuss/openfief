#!/usr/bin/env bash
# release-ci-gate.sh OWNER/NAME COMMIT: stops a release unless CI's run of COMMIT on main finished green
# (docs/dev/pipeline.md#releases; release.yml runs it before it publishes anything). It fails closed: no run, a run
# that hasn't ended, one that didn't succeed and an answer of GitHub's that can't be read each stop the release,
# and no argument or variable skips the check. Needs gh with GH_TOKEN (actions: read) and gojq on PATH.
set -euo pipefail

repo="${1:?usage: release-ci-gate.sh OWNER/NAME COMMIT}"
sha="${2:?usage: release-ci-gate.sh OWNER/NAME COMMIT}"

stop() {
  echo "release: $*" >&2
  exit 1
}

[[ "$sha" =~ ^[0-9a-f]{40}$ ]] || stop "'$sha' is not a full commit SHA"

runs="$(gh api "repos/$repo/actions/workflows/ci.yml/runs?head_sha=$sha&branch=main&per_page=100")" ||
  stop "CI's runs of $sha can't be read from GitHub (gh's message is above). Start the release again once the API answers."

# The newest of the runs that a push to main or a start by hand made; a pull request's run tests a merge, not this
# commit. "none" when there is none.
latest="$(gojq -r --arg sha "$sha" '
  [.workflow_runs[]
    | select(.head_sha == $sha and .head_branch == "main" and (.event == "push" or .event == "workflow_dispatch"))]
  | max_by(.run_number)
  | if . == null then "none" else "\(.status) \(.conclusion // "-") \(.html_url)" end' <<<"$runs")" ||
  stop "GitHub's answer about CI's runs of $sha can't be parsed. Start the release again, and if it repeats, read the answer with gh api."

read -r status conclusion url <<<"$latest" || true
case "$status $conclusion" in
  "completed success") echo "release: CI's run of $sha on main finished green: $url" ;;
  "none ") stop "CI has no run of $sha on main. Start CI on main (Actions, CI, Run workflow), wait until it is green, then start the release again." ;;
  completed\ *) stop "CI's run of $sha on main finished $conclusion: $url. Re-run its failed jobs, or fix main, and start the release from a commit whose run is green." ;;
  "" | " ") stop "GitHub's answer about CI's runs of $sha is empty. Start the release again once the API answers." ;;
  *) stop "CI's run of $sha on main hasn't finished ($status): $url. Wait until it is green, then start the release again." ;;
esac
