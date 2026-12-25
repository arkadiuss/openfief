---
title: Signing in opens the page that was asked for
status: active
origin:
  kind: agent
  ref: The coordinator session's brief for the return after login, 2026-12-24
  recorded_at: '2026-12-24T16:02:01.268Z'
id: SCEN-ui-return-after-login
type: scenario
---
Given no session, when the browser opens an approval's or any other listed page and signs in with a passkey or as a demo visitor, then that page opens with the parameters that choose what it shows. Given an address that names another host, a scheme, a path with something hidden in it, the login page, a part of a page or a question to the model, then the overview opens and nothing of that address is kept.