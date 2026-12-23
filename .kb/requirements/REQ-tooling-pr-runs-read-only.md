---
title: A CI run started by a pull request must ask for no write permission, in its own jobs or in any reusable workflow they call, and no workflow may trigger on pull_request_target.
status: open
text_ref: docs/dev/pipeline.md#permissions
semantic_text: A CI run started by a pull request must ask for no write permission, in its own jobs or in any reusable workflow they call, and no workflow may trigger on pull_request_target.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_inventory:
  - claim_key: CLAIM-247E68EC78AE0CE6
    claim_text: A CI run started by a pull request must ask for no write permission, in its own jobs or in any reusable workflow they call, and no workflow may trigger on pull_request_target
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 174
    subjects:
      - tooling.pr_run_permissions
semantic_source_hash: 30b508734224824dab28a3ebaa5a4f1eeab777152ac33850b8903fd78d5fef91
logic_claims:
  - CLAIM-247E68EC78AE0CE6
rationale: 'A review of the alpha.2 release found that pull request runs asked for packages: write and id-token: write through the images job; the repository is public, so a fork''s or Renovate''s pull request runs code its author wrote under whatever the jobs ask for. The author deferred the fix to after the tag and then asked for it, with signing kept in images.yml on main so the signer identity installs trust doesn''t change.'
origin:
  kind: agent
  recorded_at: '2026-12-23T00:53:24.141Z'
id: REQ-tooling-pr-runs-read-only
type: req
---
A CI run started by a pull request must ask for no write permission, in its own jobs or in any reusable workflow they call, and no workflow may trigger on pull_request_target.

## Context

A review of the alpha.2 release found that pull request runs asked for packages: write and id-token: write through the images job; the repository is public, so a fork's or Renovate's pull request runs code its author wrote under whatever the jobs ask for. The author deferred the fix to after the tag and then asked for it, with signing kept in images.yml on main so the signer identity installs trust doesn't change.

## Source

docs/dev/pipeline.md#permissions
