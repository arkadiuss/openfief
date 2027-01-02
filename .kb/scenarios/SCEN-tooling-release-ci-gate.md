---
title: A release from a commit without a green CI run stops
status: active
origin:
  kind: agent
  ref: docs/dev/pipeline.md, Releases
  recorded_at: '2027-01-01T23:11:18.000Z'
id: SCEN-tooling-release-ci-gate
type: scenario
---
Given a commit whose CI run on main is missing, unfinished, failed or unreadable, when the owner starts a release of it that is not a dry run, then the plan job fails with what to do and nothing is built, signed or published.