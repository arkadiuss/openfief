---
title: The pl-treasury-bonds connector's config must name no account.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-118#3
approved_by: author, 2027-01-01
approval_ref: 'the author''s answer in the session of 2027-01-01: yes, replace only the name in the firm requirements that name the connector, and nothing else of them'
semantic_text: The pl-treasury-bonds connector's config must name no account.
origin:
  kind: import
  ref: design-decisions:D-118#3
  approved_by: author, 2027-01-01
  recorded_at: '2027-01-01T10:02:32.000Z'
semantic_inventory:
  - claim_key: CLAIM-1998F7950B021F88
    claim_text: The pl-treasury-bonds connector's config must name no account
    role: normative
    status: modeled
    span:
      start: 0
      end: 61
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 23436a8ae47784ae506b2060ee6555dbf3886500ca66b51e1c486bf0225e9baa
logic_claims:
  - CLAIM-1998F7950B021F88
id: REQ-pl-treasury-bonds-config-names-no-account
type: req
---
The pl-treasury-bonds connector's config must name no account.

## Context

The pl-treasury-bonds plugin's config named the OpenFief account it booked every lot into, so the owner typed an account ID at install, before the first-run wizard had created that account (question #4 on docs/implementation-questions.md); D-72 already spares the owner from typing broker account numbers. Since the core hands each lot to the connector with its account (REQ-ingest-bond-lot-handed-with-account), the author decided on 2026-10-31 that the config names none.

## Why this changed

On 2027-01-01 the author named the connector for the country whose bonds it serves (D-318), so the plugin and its institution are called pl-treasury-bonds. Only the name differs from the earlier requirement.

## Source

> The core hands each bond lot to the connector together with the account the owner entered it on, so one pl-treasury-bonds instance serves every bond account and its config names none.

OpenFief author decisions (docs/DESIGN.md, section 3.2), design-decisions:D-118#3