---
title: The agent is installed again before the owner signs
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the merge of the approvals with the fiefs' rights, 2026-12-25
  recorded_at: '2026-12-26T01:23:28.469Z'
id: SCEN-fiefs-signed-agent-install
type: scenario
---
Given a new or a suspended fief that the owner was asked to approve, when its agent's plugin is installed again before they sign, then the approval is refused and the fief stays as it was, and a new request names the new install; given an active fief whose agent was installed again, then a larger lease and a more autonomous mode are refused, and a smaller lease and a lower mode are not.