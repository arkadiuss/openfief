---
title: An agent sends an allowed ISIN under another name
status: active
origin:
  kind: agent
  ref: Coordinator session's findings from the review of the order gateway's audit and bounds, 2026-12-25
  recorded_at: '2026-12-25T17:00:21.684Z'
id: SCEN-execution-instrument-named-as-known
type: scenario
---
Given a fief that may trade an instrument
When its agent sends an intent for the instrument's ISIN with another symbol
Then the intent is refused because the symbol isn't one OpenFief knows for the ISIN
And nothing of it is stored
When OpenFief knows no symbol for the ISIN
Then an intent under any symbol is refused, and the refusal says that.