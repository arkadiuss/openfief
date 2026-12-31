---
title: Fiefs Kill Ends Unsigned Requests
status: active
fact_kind: subject
subject_key: fiefs.kill_ends_unsigned_requests
origin:
  kind: agent
  ref: design-decisions:D-275#5
  recorded_at: '2026-12-31T19:28:20.000Z'
id: FACT-SUBJECT-FIEFS-KILL-ENDS-UNSIGNED-REQUESTS
type: fact
---
What D-275 decides on this: A kill ends every request in its scope that the owner hasn't signed yet, for a new fief, a lease change, a mode change or a looser setting.