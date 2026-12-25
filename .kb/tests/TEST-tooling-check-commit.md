---
title: The hook runs the selector's plan
status: active
sourceFile: scripts/tests/check-commit.test.sh
origin:
  kind: agent
  ref: 'The author''s answer to the coordinator session, 2026-12-25: yes, make both changes'
  recorded_at: '2026-12-25T13:43:04.176Z'
id: TEST-tooling-check-commit
type: test
verification_scope: integration
---
Runs scripts/check-commit.sh in a throwaway git repository with a fake go and a fake task: the plan's steps run in order with a variable holding spaces kept as one argument, and a task reading standard input cannot swallow the next line; the tool receives the staged changes and both modules' package listings; a failing step stops the rest and fails the hook; a failing selector runs nothing; FULL selects the full check; a merge being committed is planned from its staged diff like any commit and not run in full; each step's time and the total are printed, also after a failing step; the steps run with KIBI_COVERAGE_CACHE=latest, unless the caller set it; DRY_RUN plans without running and prints no times.
