---
title: Given a fief that is approved, voided, approved again, activated, suspended and revoked, when its history is read, then each change is there with its reason
status: active
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:31.068Z'
id: SCEN-fiefs-transitions-kept
type: scenario
---
Given a fief that a kill sends back to proposed, that is approved again, activated, suspended by a fill past its limit and revoked, when its history is read in one page or in pages of three, then every change is there once, the latest first, with the decisions and the breach between them. Given an attempt to delete a row, then the database refuses it.

Amounts and instruments are synthetic.