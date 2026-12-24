---
title: A core that asks for no approval
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:04.414Z'
id: SCEN-ui-approvals-follow-the-core
type: scenario
---
Given a core that serves no kind of approval, when the owner opens the overview or the Inbox, then nothing links to approvals and their pages answer 404; and when a core that serves one fails to answer, then the link stays without a count.