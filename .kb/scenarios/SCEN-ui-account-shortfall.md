---
title: The account's page says why it is behind
status: active
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: the account page showed an old date and never said why; D-36 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:21:21.000Z'
id: SCEN-ui-account-shortfall
type: scenario
---
Given an EDO0932 lot without the CPI of July 2023, when the owner opens the account, then the page says that EDO0932 has no inflation reading for July 2023 yet, so the account is valued through 31 August 2023.