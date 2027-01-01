---
title: On a scheduled wake the orchestrator has the agent run with its current context.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-260#2
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: On a scheduled wake the orchestrator has the agent run with its current context.
origin:
  kind: import
  ref: design-decisions:D-260#2
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-85833752EC4E3BCA
    claim_text: On a scheduled wake the orchestrator has the agent run with its current context
    role: descriptive
    status: missing
    span:
      start: 0
      end: 79
    subjects:
      - orchestration.scheduled_wake_runs_the_agent
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d50330b92ad8f07a3b05d6e5c71eaaa5e92a59edd7d2ee5db50a9f5b16fbb0d2
logic_claims:
  - CLAIM-85833752EC4E3BCA
id: REQ-decision-d260-2-scheduled-wake-runs-the-agent
type: req
---
On a scheduled wake the orchestrator has the agent run with its current context.

## Context

The first row of the event table. The agent asks for its fief, its thesis and prices during the wake, so it gets them as they are then.

## Source

> | Scheduled wake | Orchestrator | The agent | The agent runs with its current context |

docs/DESIGN.md, D-260.