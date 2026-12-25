---
title: A link in a mail opens its page for someone who is signed in
status: active
origin:
  kind: agent
  ref: The coordinator session's brief for the return after login, 2026-12-24
  recorded_at: '2026-12-24T16:02:01.712Z'
id: SCEN-ui-link-from-another-site
type: scenario
---
Given a signed-in browser and a link to a page on another site, when the person follows it, then the browser holds back the SameSite=Strict cookie, the UI opens the page once more from itself, and the page shows with no new sign-in. Given a browser with no session, then the login page shows and stays.