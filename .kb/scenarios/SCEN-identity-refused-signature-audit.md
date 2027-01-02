---
title: The owner's signature of a kill doesn't verify while the audit log is blocked
status: active
origin:
  kind: agent
  ref: The review of alpha.4 on refused kill, sale and revocation signatures that left no audit entry
  recorded_at: '2027-01-01T18:01:55.000Z'
id: SCEN-identity-refused-signature-audit
type: scenario
---
Given a kill begun in the owner's session,
when what is handed in doesn't sign it and the audit log takes no entry,
then the kill is refused at once,
and one refused entry is written when the log takes it.