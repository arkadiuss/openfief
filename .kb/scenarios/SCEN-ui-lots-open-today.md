---
title: The lots tab lists the lots open today
status: active
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: lots bought after the valued-through date were invisible and couldn''t be deleted; D-100 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:26:04.000Z'
id: SCEN-ui-lots-open-today
type: scenario
---
Given an account valued only through an old day and a lot bought after it, when the owner opens the lots tab without a date, then the tab says it shows the lots open today, and the newer lot is there with its delete button; with a date in the address it shows that day's.