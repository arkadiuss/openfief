---
title: The CLI must install the catalog entry of the name and version the owner gives with --version, and refuse a version given with an image reference.
status: open
rationale: The catalog keeps every release's entries (D-44), so from the second release on every first-party name is shared and the bare name is refused (D-90); 2026.11.0-alpha.2's install guide failed there. Mirrors `openfief plugin upgrade <instance> <version>`.
semantic_text: '`openfief plugin install <name> --version <version>` must install the one catalog entry of that name and that version, so the owner picks among the versions a shared name lists (D-90), and must refuse a version given with an image reference, whose digest names the version already.'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3778195210ba042ec56627666497f90ad5104cd8cae1f4d5cacdd549f18490a7
semantic_inventory:
  - claim_key: CLAIM-E448E7779CFDE334
    claim_text: '`openfief plugin install <name> --version <version>` must install the one catalog entry of that name'
    role: normative
    status: modeled
    span:
      start: 0
      end: 100
  - claim_key: CLAIM-3D48977050B84FD0
    claim_text: that version, so the owner picks among the versions a shared name lists (D-90), and must refuse a version given with an image reference, whose digest names the version already
    role: normative
    status: modeled
    span:
      start: 105
      end: 280
logic_claims:
  - CLAIM-E448E7779CFDE334
  - CLAIM-3D48977050B84FD0
origin:
  kind: agent
  recorded_at: '2026-12-22T23:49:32.869Z'
id: REQ-plugins-cli-install-version
type: req
---
`openfief plugin install <name> --version <version>` must install the one catalog entry of that name and that version, so the owner picks among the versions a shared name lists (D-90), and must refuse a version given with an image reference, whose digest names the version already.

## Context

The catalog keeps every release's entries (D-44), so from the second release on every first-party name is shared and the bare name is refused (D-90); 2026.11.0-alpha.2's install guide failed there. Mirrors `openfief plugin upgrade <instance> <version>`.
