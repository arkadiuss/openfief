---
title: A single pl-treasury-bonds connector instance must be able to serve every bond account.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-118#2
approved_by: author, 2027-01-01
approval_ref: 'the author''s answer in the session of 2027-01-01: yes, replace only the name in the firm requirements that name the connector, and nothing else of them'
semantic_text: A single pl-treasury-bonds connector instance must be able to serve every bond account.
origin:
  kind: import
  ref: design-decisions:D-118#2
  approved_by: author, 2027-01-01
  recorded_at: '2027-01-01T10:02:32.000Z'
semantic_inventory:
  - claim_key: CLAIM-AA7674E8533AA335
    claim_text: A single pl-treasury-bonds connector instance must be able to serve every bond account
    role: normative
    status: modeled
    span:
      start: 0
      end: 86
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bf8dc9bc6160d44e145254ca112414e7d4dbd85419b962a5f0dda2fb7d2678b2
logic_claims:
  - CLAIM-AA7674E8533AA335
id: REQ-pl-treasury-bonds-one-instance-all-accounts
type: req
---
A single pl-treasury-bonds connector instance must be able to serve every bond account.

## Context

Once the core hands each bond lot to the connector with the account it was entered on (REQ-ingest-bond-lot-handed-with-account), the connector no longer needs one instance per account: the owner installs it once and binds it to each bond account, as with any connector instance (D-48). The author decided this on 2026-10-31, answering the implementation's question about the connector naming its account in its config (question #4 on docs/implementation-questions.md).

## Why this changed

On 2027-01-01 the author named the connector for the country whose bonds it serves (D-318), so the plugin and its institution are called pl-treasury-bonds. Only the name differs from the earlier requirement.

## Source

> The core hands each bond lot to the connector together with the account the owner entered it on, so one pl-treasury-bonds instance serves every bond account and its config names none.

OpenFief author decisions (docs/DESIGN.md, section 3.2), design-decisions:D-118#2