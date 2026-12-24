---
title: A kibi query may return more than 8 MiB
status: active
origin:
  kind: agent
  recorded_at: '2026-12-24T03:21:20.890Z'
id: TEST-tooling-kibi-output-cap
type: test
---
Runs kibi-cli's own Prolog wrapper on a query that writes 9 MiB, and checks the same limit in kibi-runtime's two bundles. kibi stops a query past 8 MiB, and its check asks for every symbol in one query: on 2026-12-24 a branch with a few hundred symbols more than main passed the limit, and kibi check could not run there. The kibi-cli and kibi-runtime patches raise it to 64 MiB. Without them the test fails with kibi's ENOBUFS message.