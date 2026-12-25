---
title: The docs build reuses the coverage report while its inputs are unchanged, never in CI
status: active
origin:
  kind: agent
  ref: 'The author''s answer to the coordinator session, 2026-12-25: yes, make both changes'
  recorded_at: '2026-12-25T14:03:13.954Z'
id: SCEN-tooling-kibi-coverage-cached
type: scenario
---
Given a coverage report the docs build generated outside CI, when it builds again and the working-tree contents of the .kb files, the installed kibi-cli and kibi-core versions and both local kibi patches are unchanged, then it copies the kept report without calling kibi and prints that it reused the cached report for that key; when any of them changed, it asks kibi again and keeps the new report, with only the newest few kept. In the pre-commit hook, which sets KIBI_COVERAGE_CACHE=latest, it copies the newest report the same kibi and patches made although the .kb files changed since, and says so. Under CI, with KIBI_COVERAGE_CACHE=off, or with proof runs ingested into .kb/proof/runs, it always asks kibi and neither reads nor writes the cache; a report kibi answered from a store that wasn't fresh is not kept, except in the hook, under a name that only the hook reads.