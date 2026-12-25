---
title: A grant that ended more than once can be revoked again
status: active
origin:
  kind: agent
  ref: The security review's finding on grants changed at once, 2026-12-24
  recorded_at: '2026-12-25T01:45:46.990Z'
id: SCEN-identity-grants-ended-twice
type: scenario
---
Given a grant that ended, was given again and ended again, when it is revoked once more, alone or in a change that adds another, then that succeeds and the model holds nothing of it, and a grant given meanwhile is kept.