---
title: EODHD's usage answer is read for its numbers alone
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The EODHD adapter must read only the day, the requests used and the daily limit from EODHD's usage answer, must take nothing as used today when the day is null or earlier than today, must refuse one about a later day, without a day, or whose numbers make no sense, and must put nothing of the answer or the API key into an error; it must not follow a redirect.
origin:
  kind: agent
  ref: The review of alpha.4 on EODHD usage answers refused before a day's first request
  recorded_at: '2027-01-01T19:52:01.000Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fc8c2dd11b14578333528381c7af4060630bc9bbb5eee7cf3fdac103dd096a70
semantic_inventory:
  - claim_key: CLAIM-F6F0FD1EA0A6013F
    claim_text: The EODHD adapter must read only the day, the requests used
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 59
    subjects:
      - valuation.eodhd_usage
  - claim_key: CLAIM-8BBEBC84EC62B923
    claim_text: the daily limit from EODHD's usage answer, must take nothing as used today when the day is null or earlier than today, must refuse one about a later day, without a day, or whose numbers make no sense, and must put nothing of the answer or the API key into an error
    role: normative
    status: ontology_gap
    span:
      start: 64
      end: 328
    subjects:
      - valuation.eodhd_usage
  - claim_key: CLAIM-D3EEB09554B977DC
    claim_text: it must not follow a redirect
    role: normative
    status: missing
    span:
      start: 330
      end: 359
    subjects:
      - valuation.eodhd_usage
logic_claims:
  - CLAIM-F6F0FD1EA0A6013F
  - CLAIM-8BBEBC84EC62B923
  - CLAIM-D3EEB09554B977DC
id: REQ-valuation-eodhd-usage
type: req
rationale: 'The answer holds the name and email address of the account''s owner. Before a key''s first request the day is null, and before a day''s first it is an earlier one: refusing those made a sync wait. No real answer was recorded. This requirement is exploratory, for the author to confirm or change.'
---
The EODHD adapter must read only the day, the requests used and the daily limit from EODHD's usage answer, must take nothing as used today when the day is null or earlier than today, must refuse one about a later day, without a day, or whose numbers make no sense, and must put nothing of the answer or the API key into an error; it must not follow a redirect.

## Context

The answer holds the name and email address of the account's owner. Before a key's first request the day is null, and before a day's first it is an earlier one: refusing those made a sync wait. No real answer was recorded. This requirement is exploratory, for the author to confirm or change.

## Source

The review of alpha.4 on EODHD usage answers refused before a day's first request.