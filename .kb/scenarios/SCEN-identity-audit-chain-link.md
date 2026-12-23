---
title: A changed, removed, inserted or moved entry breaks the audit chain
status: active
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:24.947Z'
id: SCEN-identity-audit-chain-link
type: scenario
---
Given a log of entries, when a field of one is changed, or an entry is removed, inserted or moved, then the entry's own hash or the link of the one after it no longer fits.