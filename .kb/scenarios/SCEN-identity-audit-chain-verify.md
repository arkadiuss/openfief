---
title: The owner checks the audit chain, alone and against a kept head
status: active
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:27.973Z'
id: SCEN-identity-audit-chain-verify
type: scenario
---
Given an intact log, when the owner runs core audit verify, then it prints the number of entries and the head's ID and hash and changes nothing. Given a damaged log, then it names the first damaged entry and the kind of damage and exits with an error. Given a log cut off at the end or rewritten with every hash made again, then only the head the owner kept shows it.