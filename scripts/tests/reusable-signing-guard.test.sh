#!/usr/bin/env bash
# Every reusable workflow that signs runs its signing jobs only in OpenFief's own repository (D-181;
# kibi: TEST-tooling-reusable-signing-guard). Any repository can call a workflow with a workflow_call trigger, and in
# a called workflow github.repository is the caller's, so a job that may request an OIDC token (id-token: write)
# must have an `if` that requires github.repository == 'arkadiuss/openfief' as a conjunct, not inside an `||`.
# And a pull request's run asks for no write permission (kibi: TEST-tooling-pr-runs-read-only): no workflow triggers
# on pull_request_target, and every job a pull_request event can run, with every job of a reusable workflow it calls,
# asks for read permissions only (docs/dev/pipeline.md#permissions).
# Checks the real workflows, then synthetic ones the checks must refuse. Needs gojq on PATH; fully offline.
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
failures=0
cases=0
guard="github.repository == 'arkadiuss/openfief'"

# unguarded prints "<file>: <job>" for each job of the workflow file $1 that may request an OIDC token, in a workflow
# another repository can call, whose `if` doesn't require the repository guard. A job inherits the workflow's
# permissions when it sets none of its own. The guard counts only as a conjunct of the top-level `&&` chain.
unguarded() {
  gojq -r --yaml-input --arg guard "$guard" --arg file "$(basename "$1")" '
    def callable: (.on // .true) as $on
      | ($on | type) as $t
      | if $t == "string" then $on == "workflow_call"
        elif $t == "array" then any($on[]; . == "workflow_call")
        elif $t == "object" then $on | has("workflow_call")
        else false end;
    def oidc($p): $p == "write-all" or (($p | type) == "object" and $p["id-token"] == "write");
    def conjuncts: gsub("^\\s*\\$\\{\\{\\s*|\\s*\\}\\}\\s*$"; "") | [splits("\\s*&&\\s*")]
      | map(gsub("^\\s*\\(?\\s*|\\s*\\)?\\s*$"; ""));
    select(callable) | . as $wf
    | .jobs // {} | to_entries[]
    | select(oidc(.value.permissions // $wf.permissions))
    | select(((.value.if // "") | tostring | conjuncts | index($guard)) == null)
    | "\($file): \(.key)"' "$1"
}

# check records one case: the guard check of the workflow files $3... must find exactly $2 (empty for none).
check() {
  local name="$1" want="$2" got="" f
  shift 2
  cases=$((cases + 1))
  for f in "$@"; do
    got+="$(unguarded "$f")"$'\n'
  done
  got="$(sed '/^$/d' <<<"$got")"
  if [ "$got" != "$want" ]; then
    echo "FAIL: $name: want '$want', got '$got'" >&2
    failures=$((failures + 1))
  fi
}

# The real workflows: every signing job of a reusable workflow is guarded.
check "the repository's workflows" "" "$root/.github/workflows"/*.yml
# And the guard check sees them: images.yml and deploy-demo.yml are reusable and sign.
signing="$(gojq -r --yaml-input '
  select((.on // .true) | type == "object" and has("workflow_call")) | . as $wf
  | [.jobs[] | select((.permissions // $wf.permissions)["id-token"]? == "write")] | select(length > 0)
  | input_filename' "$root/.github/workflows"/*.yml | xargs -n1 basename | sort | tr '\n' ' ')"
cases=$((cases + 1))
if [ "$signing" != "deploy-demo.yml images.yml " ]; then
  echo "FAIL: the reusable signing workflows are $signing, want deploy-demo.yml and images.yml" >&2
  failures=$((failures + 1))
fi

write() { printf '%s\n' "$2" >"$work/$1"; }

write unguarded.yml 'on:
  workflow_call: {}
jobs:
  sign:
    runs-on: ubuntu-24.04
    permissions:
      id-token: write
    steps: [{run: "true"}]'
check "a reusable workflow's signing job without the guard" "unguarded.yml: sign" "$work/unguarded.yml"

write or.yml "on: [push, workflow_call]
jobs:
  sign:
    if: \${{ inputs.push || $guard }}
    runs-on: ubuntu-24.04
    permissions:
      id-token: write
    steps: [{run: 'true'}]"
check "the guard inside an or" "or.yml: sign" "$work/or.yml"

write other.yml "on: workflow_call
jobs:
  sign:
    if: github.repository == 'example/openfief'
    runs-on: ubuntu-24.04
    permissions: write-all
    steps: [{run: 'true'}]"
check "another repository, write-all permissions" "other.yml: sign" "$work/other.yml"

write inherited.yml "on:
  workflow_call: {}
permissions:
  id-token: write
jobs:
  sign:
    runs-on: ubuntu-24.04
    steps: [{run: 'true'}]
  quiet:
    runs-on: ubuntu-24.04
    permissions: {}
    steps: [{run: 'true'}]"
check "a job inheriting the workflow's id-token permission" "inherited.yml: sign" "$work/inherited.yml"

write guarded.yml "on:
  workflow_call: {}
jobs:
  sign:
    if: $guard && needs.discover.outputs.images != '[]'
    runs-on: ubuntu-24.04
    permissions:
      id-token: write
    steps: [{run: 'true'}]
  sign2:
    if: \${{ (needs.a.result == 'success') && $guard }}
    runs-on: ubuntu-24.04
    permissions:
      id-token: write
    steps: [{run: 'true'}]
  build:
    runs-on: ubuntu-24.04
    permissions:
      contents: read
    steps: [{run: 'true'}]"
check "guarded signing jobs and a job that doesn't sign" "" "$work/guarded.yml"

write notreusable.yml 'on:
  push: {}
jobs:
  sign:
    runs-on: ubuntu-24.04
    permissions:
      id-token: write
    steps: [{run: "true"}]'
check "a workflow no other repository can call" "" "$work/notreusable.yml"

# pr_writes prints "<file>: <job>" for each job of the workflow files $@ that a pull_request event can run and that
# may get a write permission, and "<file>: <job> calls <workflow>: <job>" for each job of a reusable workflow such a job
# calls that asks for one; and "<file>: pull_request_target" for a workflow that a pull_request_target event starts.
# A job a pull request can't run has github.event_name != 'pull_request' as a conjunct of the top-level `&&` chain of
# its `if`. A job that sets no permissions inherits the workflow's, and with neither it gets the repository's default
# token, which may write, so it counts as writing; a called workflow's job that sets none inherits the caller's.
pr_writes() {
  local f
  for f in "$@"; do
    gojq -r --yaml-input --arg nopr "$nopr" --arg file "$(basename "$f")" '
      def triggers($e): (.on // .true) as $on
        | ($on | type) as $t
        | if $t == "string" then $on == $e
          elif $t == "array" then any($on[]; . == $e)
          elif $t == "object" then $on | has($e)
          else false end;
      def writes($p): $p == null or $p == "write-all" or (($p | type) == "object" and any($p[]; . == "write"));
      def conjuncts: gsub("^\\s*\\$\\{\\{\\s*|\\s*\\}\\}\\s*$"; "") | [splits("\\s*&&\\s*")]
        | map(gsub("^\\s*\\(?\\s*|\\s*\\)?\\s*$"; ""));
      (select(triggers("pull_request_target")) | "\($file): pull_request_target"),
      (select(triggers("pull_request")) | . as $wf
        | .jobs // {} | to_entries[]
        | select(((.value.if // "") | tostring | conjuncts | index($nopr)) == null)
        | (select(writes(.value.permissions // $wf.permissions)) | "\($file): \(.key)"),
          (.key as $job | .value.uses // empty | select(startswith("./.github/workflows/"))
            | "uses \($job) \(ltrimstr("./.github/workflows/"))"))
    ' "$f" | while read -r line; do
      case "$line" in
      uses\ *)
        read -r _ job callee <<<"$line"
        gojq -r --yaml-input --arg pre "$(basename "$f"): $job calls $callee" '
          . as $wf | .jobs // {} | to_entries[]
          | (.value.permissions // $wf.permissions) as $p
          | select($p == "write-all" or (($p | type) == "object" and any($p[]; . == "write")))
          | "\($pre): \(.key)"' "$(dirname "$f")/$callee"
        ;;
      *) printf '%s\n' "$line" ;;
      esac
    done
  done
}

nopr="github.event_name != 'pull_request'"

# check_pr records one case: the pull request check of the workflow files $3... must find exactly $2 (empty for none).
check_pr() {
  local name="$1" want="$2" got
  shift 2
  cases=$((cases + 1))
  got="$(pr_writes "$@" | sed '/^$/d')"
  if [ "$got" != "$want" ]; then
    echo "FAIL: $name: want '$want', got '$got'" >&2
    failures=$((failures + 1))
  fi
}

# The real workflows: a pull request's run writes nothing.
check_pr "the repository's workflows on a pull request" "" "$root/.github/workflows"/*.yml
# And the check sees the build a pull request runs: routed back to images.yml, as before the split, it is refused at
# both of images.yml's writing jobs.
mkdir "$work/real"
cp "$root/.github/workflows"/*.yml "$work/real/"
sed -i 's|uses: ./.github/workflows/images-build.yml|uses: ./.github/workflows/images.yml|' "$work/real/ci.yml"
check_pr "ci.yml's pull request build calling images.yml" "ci.yml: images-build calls images.yml: build
ci.yml: images-build calls images.yml: carry" "$work/real/ci.yml"

write pr-write.yml "on:
  pull_request: {}
permissions: {}
jobs:
  push:
    runs-on: ubuntu-24.04
    permissions:
      contents: read
      packages: write
    steps: [{run: 'true'}]
  read:
    runs-on: ubuntu-24.04
    permissions:
      contents: read
      packages: read
    steps: [{run: 'true'}]"
check_pr "a pull request job that writes and one that reads" "pr-write.yml: push" "$work/pr-write.yml"

write pr-default.yml "on: [pull_request]
jobs:
  build:
    runs-on: ubuntu-24.04
    steps: [{run: 'true'}]"
check_pr "a pull request job with the default token" "pr-default.yml: build" "$work/pr-default.yml"

write pr-gated.yml "on:
  pull_request: {}
  push: {}
permissions: {}
jobs:
  sign:
    if: $nopr && github.ref == 'refs/heads/main'
    runs-on: ubuntu-24.04
    permissions:
      id-token: write
    steps: [{run: 'true'}]
  either:
    if: \${{ $nopr || github.ref == 'refs/heads/main' }}
    runs-on: ubuntu-24.04
    permissions:
      id-token: write
    steps: [{run: 'true'}]"
check_pr "a job gated off pull requests, and one gated inside an or" "pr-gated.yml: either" "$work/pr-gated.yml"

write pr-callee.yml "on: workflow_call
jobs:
  sign:
    runs-on: ubuntu-24.04
    permissions:
      contents: read
      id-token: write
    steps: [{run: 'true'}]
  inherit:
    runs-on: ubuntu-24.04
    steps: [{run: 'true'}]"
write pr-caller.yml "on: pull_request
permissions: {}
jobs:
  call:
    permissions:
      contents: read
    uses: ./.github/workflows/pr-callee.yml"
check_pr "a pull request job calling a workflow that signs" "pr-caller.yml: call calls pr-callee.yml: sign" "$work/pr-caller.yml"

write pr-target.yml "on:
  pull_request_target:
    types: [opened]
permissions: {}
jobs:
  label:
    runs-on: ubuntu-24.04
    permissions:
      contents: read
    steps: [{run: 'true'}]"
check_pr "a pull_request_target trigger" "pr-target.yml: pull_request_target" "$work/pr-target.yml"

write push-only.yml "on:
  push: {}
jobs:
  sign:
    runs-on: ubuntu-24.04
    permissions: write-all
    steps: [{run: 'true'}]"
check_pr "a workflow no pull request starts" "" "$work/push-only.yml"

if [ "$failures" -gt 0 ]; then
  echo "reusable-signing-guard: $failures of $cases cases failed" >&2
  exit 1
fi
echo "reusable-signing-guard: $cases cases passed"
