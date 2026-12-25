---
title: Signing in opens the page that was asked for
status: open
firmness: exploratory
tags:
  - ui
semantic_text: After a sign-in the built-in UI must open the page that was asked for without a session, only when it is one of the UI's own whole pages on the same host and with only the parameters that choose what the page shows, and the overview otherwise.
rationale: 'A link to an approval request that ends on the overview is lost. An address that comes with the login page can be written by anyone, so the UI keeps a list of pages and parameters: a page not listed, and the overview''s question that asks a model, never open. The list is the agent''s choice.'
origin:
  kind: agent
  ref: The coordinator session's brief for the return after login, 2026-12-24
  recorded_at: '2026-12-24T16:02:05.206Z'
semantic_inventory:
  - claim_key: CLAIM-B058601E955F9632
    claim_text: After a sign-in the built-in UI must open the page that was asked for without a session, only when it is one of the UI's own whole pages on the same host and with only the parameters that choose what the page shows, and the overview otherwise
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 242
    subjects:
      - ui.return_after_login
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 422d40fc3a58fcd34f708a3c9fd9e1907fb86c0e01c56709a570b8acd51aa726
logic_claims:
  - CLAIM-B058601E955F9632
id: REQ-ui-return-after-login
type: req
---
After a sign-in the built-in UI must open the page that was asked for without a session, only when it is one of the UI's own whole pages on the same host and with only the parameters that choose what the page shows, and the overview otherwise.

## Context

A link to an approval request that ends on the overview is lost. An address that comes with the login page can be written by anyone, so the UI keeps a list of pages and parameters: a page not listed, and the overview's question that asks a model, never open. The list is the agent's choice.

## Source

The coordinator session's brief, 2026-12-24: after login the page that was asked for opens, only a path on this site, nothing that acts on a GET, never into an error loop, without weakening the cookie.