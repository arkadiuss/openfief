---
title: The built-in UI must take a new passkey and its signature as two steps behind two buttons, the second naming the new passkey and its host, must show whom an enrollment link is for, what they may view, where it works and until when before it is signed and the link only after, and must say that the device's prompt names only the site.
status: open
semantic_text: The built-in UI must take a new passkey and its signature as two steps behind two buttons, the second naming the new passkey and its host, must show whom an enrollment link is for, what they may view, where it works and until when before it is signed and the link only after, and must say that the device's prompt names only the site.
firmness: exploratory
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:34:05.550Z'
semantic_inventory:
  - claim_key: CLAIM-2E878E319835FA1F
    claim_text: The built-in UI must take a new passkey and its signature as two steps behind two buttons, the second naming the new passkey and its host, must show whom an enrollment link is for, what they may view, where it works and until when before it is signed and the link only after, and must say that the device's prompt names only the site
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 333
    subjects:
      - ui.signature_pages
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: cd879419e51a13b51536061958f0a79db9095ebc4e8b7cc5d3cd7e317fcae73e
logic_claims:
  - CLAIM-2E878E319835FA1F
id: REQ-ui-signature-pages
type: req
---
The built-in UI must take a new passkey and its signature as two steps behind two buttons, the second naming the new passkey and its host, must show whom an enrollment link is for, what they may view, where it works and until when before it is signed and the link only after, and must say that the device's prompt names only the site.

## Context

The device's prompt can't say what is signed, so the page must. It is all a page can do: one under an attacker's control says what it likes.

## Source

> Enrolling an owner passkey and issuing an enrollment link need more, since signing in counts as that check: a signature by a passkey the owner already has, bound to that exact new key, or to that link and its hostname.

docs/DESIGN.md, D-183, with the coordinator's brief.