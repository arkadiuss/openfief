---
title: An account's status names what it waits for
status: active
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: the account page showed an old date and never said why; D-36 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:21:21.000Z'
id: SCEN-valuation-status-names-missing-inputs
type: scenario
---
Given an account valued through a day after which a bond lacks the CPI of a month and an ETF its price, when a client reads the valuation status, then it names both instruments, what each lacks from which day, and the month of the CPI.