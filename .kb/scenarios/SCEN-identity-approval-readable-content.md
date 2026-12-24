---
title: A content that hides something is refused
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T06:36:27.372Z'
id: SCEN-identity-approval-readable-content
type: scenario
---
Given a content with a control character other than a newline or a tab, a bidirectional override, a zero-width character, a private or unassigned one, a no-break space or an empty braille cell, a stroke over the character before, 200 accents on one letter, or 60,000 newlines, when a request for it is made, then it is refused. A content with a newline or a tab is accepted, and one with letters of any script, with the marks that script writes, only for a kind whose rules allow them.