---
title: A pull request's CI run asks for no write permission
status: active
sourceFile: scripts/tests/reusable-signing-guard.test.sh
verification_scope: integration
origin:
  kind: agent
  recorded_at: '2026-12-23T00:52:45.387Z'
id: TEST-tooling-pr-runs-read-only
type: test
---
Parses every workflow under .github/workflows with gojq (pr_writes in reusable-signing-guard.test.sh) and fails when a workflow triggers on pull_request_target, or when a job a pull_request event can run, or a job of a reusable workflow such a job calls, may get a write permission: write-all, any permission set to write, or, for a job of the pull request's own workflow, no permissions at all, which means the repository's default token. A job counts as off pull requests only when its if has github.event_name != 'pull_request' as a top-level conjunct. The real workflows pass; ci.yml with its pull request build pointed back at images.yml fails at images.yml's build and carry jobs, so the check can't pass by seeing nothing; synthetic workflows with a writing job, a default token, the gate inside an or, a called workflow that signs and a pull_request_target trigger fail, while a job gated off pull requests, a job that only reads and a workflow no pull request starts pass. It reads the files: a false pass would need GitHub to grant a pull request's job more than the files ask for.