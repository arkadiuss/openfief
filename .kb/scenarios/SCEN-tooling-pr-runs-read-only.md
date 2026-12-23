---
title: A pull request's CI run builds the images without being able to push or sign them
status: active
origin:
  kind: agent
  recorded_at: '2026-12-23T00:52:46.165Z'
id: SCEN-tooling-pr-runs-read-only
type: scenario
---
Given ci.yml, which runs on pull requests, pushes to main and by hand, when a pull request opens or updates, from a fork or from a branch of this repository such as Renovate's, then every job it runs asks for read permissions only: the images it can affect are built through images-build.yml, which asks for contents: read and pushes and signs nothing, while images.yml, deploy-demo.yml and the docs deploy, which ask for packages: write, id-token: write or pages: write, run only on a push to main, by hand on main, or in a release; and no workflow triggers on pull_request_target. When ci.yml runs on main, images.yml pushes and signs as before, so the signer identity .github/workflows/images.yml@refs/heads/main is unchanged.