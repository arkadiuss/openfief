---
title: Release gate
status: active
fact_kind: subject
subject_key: release gate
origin:
  kind: agent
  ref: docs/dev/pipeline.md, Releases
  recorded_at: '2027-01-01T23:11:18.000Z'
id: FACT-tooling-release-gate
type: fact
---
The check of release.yml's plan job that CI's run on main of the commit a release starts from finished green, scripts/release-ci-gate.sh. It is not the dry run, not the browser checks the release itself runs, and not the owner-only check of who may publish.