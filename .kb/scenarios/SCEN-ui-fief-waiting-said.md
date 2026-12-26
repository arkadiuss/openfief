---
title: Given a fief with kept fills, when the owner opens it, then the page says what waits and never that nothing does
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T15:46:11.396Z'
id: SCEN-ui-fief-waiting-said
type: scenario
---
Given a fief in manual mode with a held transaction, an order without one and a booked transaction that the import changed or lost, or a fief with a kept fill, an order nobody can account for and an unfinished kill, when the owner opens its page, then each stands under Waits for you with its reason, and the page doesn't say that nothing waits. Given a core that doesn't answer or is too old to, then the page says that instead. Given a fief whose record can't be read, when the owner opens its page, then the page says what its state needs and which kills may be over it, and never that nothing waits. Given an open item of the Inbox about the fief or its order, or an open fief whose value isn't known for any reason, when the owner opens its page, then the page says so and never that nothing waits. Given an open item about the fief's whole account, such as a late comparison with the broker, when the owner opens the page of any fief of that account, then the page links it as the account's, apart from the fief's own.

Amounts and instruments are synthetic.