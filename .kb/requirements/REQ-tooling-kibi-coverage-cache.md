---
title: Outside CI, the docs build must reuse a kibi coverage report it kept for the same working-tree contents of the .kb files, installed kibi-cli and kibi-core versions and local kibi patches, and say so; in the pre-commit hook it must reuse the newest report kept for the same kibi versions and patches whatever the .kb files hold, and say so; otherwise, and always in CI, it must ask kibi for a fresh report.
status: open
text_ref: docs/dev/docs.md#build-and-publishing
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:docs-dev-docs-md-build-and-publishing
  - lane:strict
semantic_text: Outside CI, the docs build must reuse a kibi coverage report it kept for the same working-tree contents of the .kb files, installed kibi-cli and kibi-core versions and local kibi patches, and say so; in the pre-commit hook it must reuse the newest report kept for the same kibi versions and patches whatever the .kb files hold, and say so; otherwise, and always in CI, it must ask kibi for a fresh report.
logic_claims:
  - CLAIM-1B010210B8EE890B
  - CLAIM-5D698AB02F11A723
  - CLAIM-C6D27A041D304AC1
semantic_clauses:
  - Outside CI, the docs build must reuse a kibi coverage report it kept for the same working-tree contents of the .kb files, installed kibi-cli and kibi-core versions and local kibi patches, and say so
  - in the pre-commit hook it must reuse the newest report kept for the same kibi versions and patches whatever the .kb files hold, and say so
  - otherwise, and always in CI, it must ask kibi for a fresh report
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 11717935492a50f8d4e73ba4e1aa1441a73fc71087310b5b621b750af12ae3fa
semantic_inventory:
  - claim_key: CLAIM-1B010210B8EE890B
    claim_text: Outside CI, the docs build must reuse a kibi coverage report it kept for the same working-tree contents of the .kb files, installed kibi-cli and kibi-core versions and local kibi patches, and say so
    role: normative
    status: modeled
    span:
      start: 0
      end: 198
    subjects:
      - tooling.kibi_gate
  - claim_key: CLAIM-5D698AB02F11A723
    claim_text: in the pre-commit hook it must reuse the newest report kept for the same kibi versions and patches whatever the .kb files hold, and say so
    role: normative
    status: modeled
    span:
      start: 200
      end: 338
    subjects:
      - tooling.kibi_gate
  - claim_key: CLAIM-C6D27A041D304AC1
    claim_text: otherwise, and always in CI, it must ask kibi for a fresh report
    role: normative
    status: modeled
    span:
      start: 340
      end: 404
    subjects:
      - tooling.kibi_gate
origin:
  kind: agent
  ref: 'The author''s answer to the coordinator session, 2026-12-25: yes, make both changes'
  recorded_at: '2026-12-25T14:16:46.121Z'
id: REQ-tooling-kibi-coverage-cache
type: req
rationale: 'Paged, the coverage report takes from one to several minutes, which the pre-commit hook paid on nearly every commit, since nearly every commit changes .kb. The report only feeds the counts on the generated status page, so a report that is behind on a contributor''s machine hides nothing from the hook: kibi check, kibi sync and the check that a page names only kibi IDs that exist read .kb themselves. CI, which builds the published site, always asks for a fresh report, and an error in making it shows there. A report by another kibi, other patches or another version of the script is never reused, so an upgrade is tried in the hook too. The author asked for the cache on 2026-11-07, through the design session, and agreed on 2026-12-25 that the hook reuses the last report.'
---
Outside CI, the docs build must reuse a kibi coverage report it kept for the same working-tree contents of the .kb files, installed kibi-cli and kibi-core versions and local kibi patches, and say so; in the pre-commit hook it must reuse the newest report kept for the same kibi versions and patches whatever the .kb files hold, and say so; otherwise, and always in CI, it must ask kibi for a fresh report.

## Context

Paged, the coverage report takes from one to several minutes, which the pre-commit hook paid on nearly every commit, since nearly every commit changes .kb. The report only feeds the counts on the generated status page, so a report that is behind on a contributor's machine hides nothing from the hook: kibi check, kibi sync and the check that a page names only kibi IDs that exist read .kb themselves. CI, which builds the published site, always asks for a fresh report, and an error in making it shows there. A report by another kibi, other patches or another version of the script is never reused, so an upgrade is tried in the hook too. The author asked for the cache on 2026-11-07, through the design session, and agreed on 2026-12-25 that the hook reuses the last report.

## Source

> Cache the generated coverage so the commit hook doesn't pay 3-4 min on every docs commit ... CI's docs-build job must ALWAYS regenerate from scratch (no cache).

docs/dev/docs.md#build-and-publishing