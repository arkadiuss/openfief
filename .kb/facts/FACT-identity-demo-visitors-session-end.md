---
title: When a demo visitor's session ends
status: active
fact_kind: subject
subject_key: identity.demo_visitors_session_end
origin:
  kind: agent
  ref: docs/DESIGN.md, D-68
  recorded_at: '2027-01-02T04:53:57.000Z'
id: FACT-identity-demo-visitors-session-end
type: fact
---
When a session the demo authenticator issued stops being accepted: as the demo ends, not when the session would expire. Drawn from the requirement: "A session that the demo authenticator issued must be refused as soon as demo sessions are off or the database no longer carries the demo marker, under either authorization mode."