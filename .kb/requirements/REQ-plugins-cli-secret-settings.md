---
title: A value marked secret is not printed or exported
status: open
firmness: exploratory
tags:
  - plugins
  - cli
  - gitops
semantic_text: The openfief CLI must not print a config value that the config schema marks as secret, and must refuse to export a config that holds one.
rationale: Credentials belong in Secrets (D-29), an exported file goes into Git, and the D-308 task asked that no marked value be printed.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:56:35.000Z'
semantic_inventory:
  - claim_key: CLAIM-41FF8E8E4EEEE2A8
    claim_text: The openfief CLI must not print a config value that the config schema marks as secret, and must refuse to export a config that holds one
    role: normative
    status: missing
    span:
      start: 0
      end: 136
    subjects:
      - plugin_setting.secret_mark
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 97f012fb1b9947a7ff8fac05ead386093875f82fc10626fdd9525445d23b790e
logic_claims:
  - CLAIM-41FF8E8E4EEEE2A8
id: REQ-plugins-cli-secret-settings
type: req
---
The openfief CLI must not print a config value that the config schema marks as secret, and must refuse to export a config that holds one.

## Context

Credentials belong in Secrets (D-29), an exported file goes into Git, and the D-308 task asked that no marked value be printed.

## Source

docs/DESIGN.md, D-308.