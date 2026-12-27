---
title: Imported Fills Of A Trading Account
status: active
fact_kind: subject
subject_key: core.imported_fills
origin:
  kind: agent
  ref: Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T08:48:42.000Z'
id: FACT-SUBJECT-CORE-IMPORTED-FILLS
type: fact
---
The trades that an import brought into the ledger of an account with a trading connection, beside the fills that the gateway booked there, and what both together make of the account's cash and units. It isn't the import itself, nor an account without a trading connection, whose ledger alone counts.