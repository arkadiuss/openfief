---
title: Given a last close from Friday, when it is read over the weekend and in later sessions, then its age counts only the sessions that opened since
status: active
origin:
  kind: agent
  ref: Author decisions D-243, D-248, D-273, D-277, D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:46:27.171Z'
id: SCEN-execution-latest-price
type: scenario
---
Given a last close from Friday, when it is read over the weekend and in later sessions, then its age counts only the sessions that opened since. Given a price without a source, from a session that hasn't opened or from a day without one, when a quote is asked for, then there is none. Given a connector with no price, when an intent is submitted, then the price band denies it, and when the owner approves one that waits, then it keeps waiting. Given prices or a calendar that are down, when market data is asked for, then it fails. Given a connector that answers with another ISIN or with several listings, when the latest price is asked for, then there is none.

Amounts and instruments are synthetic.