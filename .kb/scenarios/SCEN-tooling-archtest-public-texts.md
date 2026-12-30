---
title: Given a service that passes a wrapped error to connect.NewError, when the architecture tests run, then they name it
status: active
origin:
  kind: agent
  ref: Author's message of 2026-12-29 after the first real deployment, that errors be typed and their messages better everywhere, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T23:37:33.767Z'
id: SCEN-tooling-archtest-public-texts
type: scenario
---
Given a service that passes an error, a wrapped error or a plain sentinel to connect.NewError, one that quotes an error in a public text, one that hands connect.NewError on as a value and a sentinel whose text names an ID, when the architecture tests run, then each is named, while a public text of an error, a general text and one that counts are not.