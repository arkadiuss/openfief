---
title: An agent names an instrument by a symbol that isn't its own
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to merge the order gateway's audit with the fiefs' rules, 2026-12-25
  recorded_at: '2026-12-25T19:49:05.018Z'
id: SCEN-execution-instrument-named-as-known
type: scenario
---
Given a fief with an allow-list
When its agent sends an intent for an ISIN that isn't on the list, or for one that is, with a message as the symbol
Then the allow-list rejects the intent and the market data isn't asked
And the intent is stored with the ISIN in the place of the symbol
When the owner's market data has another symbol for the ISIN of a listed instrument, or none
Then an intent for it is refused, and the refusal says which of the two it is
And nothing of it is stored