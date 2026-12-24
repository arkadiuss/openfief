---
title: The shipped database manifests pin the major version
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md at 538e5107, whose texts the author approved on 2026-12-24
  recorded_at: '2026-12-24T09:07:53.630Z'
id: SCEN-deploy-database-major-pinned
type: scenario
---
Given the manifests of the database clusters we ship and test, when their image is read, then each pins PostgreSQL 18.