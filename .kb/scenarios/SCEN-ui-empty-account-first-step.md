---
title: Given a bond account without a lot, when the owner opens it, then it says that bonds are pasted from the bond service or entered one by one and offers to add them
status: active
origin:
  kind: agent
  ref: Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T19:55:22.588Z'
id: SCEN-ui-empty-account-first-step
type: scenario
---
Given a bond account without data, then its first tab offers the lot form. Given an account a connector syncs, then it names the first sync when its time is known and offers to start it. Given an account without a connector, then it offers to connect one. Given a viewer, then no step is offered. Given a sync the owner started, then the page says that it runs until an attempt ended since, for ten minutes at most. Given a connector that was uninstalled, then the page names it: an account for lots or files offers no second one but says to install it again or to delete the account and add it again, and one that syncs offers to connect another. Given a connector that waits for approval or doesn't run, then the page says so and leads to the plugins page. Given an account for lots or files with more than one connector, then the page says to delete it and add it again from one source. Given a bond account, with data or without, whose lot the core would refuse, then its head offers no lot entry. Given a connector that is starting, then the page says to look again in a few minutes and offers no step. Given a connector that is starting and that the operator has checked, then the page also links to its row on the plugins page, which has the command that shows what keeps it from starting.

Amounts and instruments are synthetic.