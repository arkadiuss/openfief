---
title: Tooling PR Run Permissions
status: active
fact_kind: subject
subject_key: tooling.pr_run_permissions
origin:
  kind: agent
  recorded_at: '2026-12-23T00:53:13.520Z'
id: FACT-SUBJECT-AA548A26247129CC
type: fact
---
The GITHUB_TOKEN permissions a CI run started by a pull request asks for: those of every job of ci.yml a pull_request event can run and of every job of a reusable workflow those jobs call, and whether any workflow triggers on pull_request_target. Not the permissions of runs on main, by hand or in a release, which tooling.ci_jobs and the release requirements cover.