---
title: Given a bond account without a lot, when the owner opens it, then it says that bonds are pasted from the bond service or entered one by one and offers to add them
status: active
origin:
  kind: agent
  ref: Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:59:35.962Z'
id: SCEN-ui-empty-account-first-step
type: scenario
---
Given a bond account without data, then its first tab offers the lot form. Given an account a connector syncs, then it names the first sync when its time is known and offers to start it. Given an account without a connector, then it offers to connect one. Given a viewer, then no step is offered. Given a sync the owner started, then the page says that it runs until an attempt ended since, for ten minutes at most. Given a connector that was uninstalled, then the page says that none is connected. Given an account for lots or files with more than one connector, then the page says to delete it and add it again from one source.

Amounts and instruments are synthetic.