---
title: EODHD's usage answer is read for its numbers alone
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The EODHD adapter must read only the day, the requests used and the daily limit from EODHD's usage answer, must refuse one that isn't about today or whose numbers make no sense, and must put nothing of the answer or the API key into an error; it must not follow a redirect.
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:10:42.615Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0fd3ef4053646abf912d96a23d645c330ca7819440ceda98640a1be709b46dd1
semantic_inventory:
  - claim_key: CLAIM-F6F0FD1EA0A6013F
    claim_text: The EODHD adapter must read only the day, the requests used
    role: normative
    status: missing
    span:
      start: 0
      end: 59
    subjects:
      - valuation.eodhd_usage
  - claim_key: CLAIM-B6A2F04A5E4AF4E1
    claim_text: the daily limit from EODHD's usage answer, must refuse one that isn't about today or whose numbers make no sense, and must put nothing of the answer or the API key into an error
    role: normative
    status: missing
    span:
      start: 64
      end: 241
    subjects:
      - valuation.eodhd_usage
  - claim_key: CLAIM-D3EEB09554B977DC
    claim_text: it must not follow a redirect
    role: normative
    status: missing
    span:
      start: 243
      end: 272
    subjects:
      - valuation.eodhd_usage
logic_claims:
  - CLAIM-F6F0FD1EA0A6013F
  - CLAIM-B6A2F04A5E4AF4E1
  - CLAIM-D3EEB09554B977DC
id: REQ-valuation-eodhd-usage
type: req
---
The EODHD adapter must read only the day, the requests used and the daily limit from EODHD's usage answer, must refuse one that isn't about today or whose numbers make no sense, and must put nothing of the answer or the API key into an error; it must not follow a redirect.

## Context

The answer holds the name and email address of the account's owner. No real answer was recorded. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25