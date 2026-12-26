---
title: Given a fief whose price got too old, when the owner opens it, then the page has the value its limit is checked by and the price's day
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T04:58:53.352Z'
id: SCEN-ui-fief-value-by-latest
type: scenario
---
Given a fief whose newest close is of 3 March, when its page is read on 20 March, then the value and the peak stand there with that day and with a note that the value doesn't raise the peak, and the strict value is unset. Given what the fief held was never stored, or trading is off, then the page says so in words and that the limit isn't checked.

Amounts and instruments are synthetic.