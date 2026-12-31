---
title: Given the bond connector is installed, when the owner adds an account and picks Polish treasury bonds, then the account has its connector and institution and the lot form opens
status: active
origin:
  kind: agent
  ref: Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:06:00.110Z'
id: SCEN-ui-account-source
type: scenario
---
Given three connectors that feed accounts and one for prices, then the form offers the three and none yet. When the owner picks one, then the core gets its instance and institution. Given a picked broker account, then its own connector is used.

Amounts and instruments are synthetic.