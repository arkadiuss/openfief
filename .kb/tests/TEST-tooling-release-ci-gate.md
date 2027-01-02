---
title: A release starts only from a commit whose CI run on main finished green
status: active
sourceFile: scripts/tests/release-ci-gate.test.sh
verification_scope: integration
origin:
  kind: agent
  ref: docs/dev/pipeline.md, Releases
  recorded_at: '2027-01-01T23:11:18.000Z'
id: TEST-tooling-release-ci-gate
type: test
---
Runs scripts/release-ci-gate.sh against a fake gh: a green run of the commit on main passes; no run, a pull request's, another commit's or branch's run, a queued, running, failed or cancelled run, a newer failed run after a green one, and an API that errors or answers something else each stop. Reads release.yml: the plan job runs the gate on the run's commit unless it is a dry run, it can't fail softly, the job may read runs and contents only, and every other job needs it.