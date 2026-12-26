---
title: Given a fief with kept fills, when the owner opens it, then the page says what waits and never that nothing does
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T07:19:18.031Z'
id: SCEN-ui-fief-waiting-said
type: scenario
---
Given a fief in manual mode with a held transaction, an order without one and a booked transaction that the import changed or lost, or a fief with a kept fill, an order nobody can account for and an unfinished kill, when the owner opens its page, then each stands under Waits for you with its reason, and the page doesn't say that nothing waits. Given a core that doesn't answer or is too old to, then the page says that instead. Given a fief whose record can't be read, when the owner opens its page, then the page says what its state needs and which kills may be over it, and never that nothing waits.

Amounts and instruments are synthetic.