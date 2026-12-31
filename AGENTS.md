# OpenFief: agent guide

Self-hosted portfolio tracker and orchestrator for AI investment agents (docs/OVERVIEW.md). Status: pre-1.0 alpha. M0 (tracker plus Polish imports) is built: the core, the plugin operator, the built-in UI and the first-party connectors; alphas are released. M1 (the control plane for agents) is being built: agents trade inside an approved fief with a simulated broker, on a demo only. They are off by default, there is no real broker yet, and an ordinary install starts none. Later milestones are design only (docs/DESIGN.md).

## Authority, highest first

1. Ground rules `[GR-n]` in docs/DESIGN.md. Never edit them.
2. Author decisions `[D-n]` in docs/DESIGN.md.
3. Requirements in kibi (`.kb/`). Change them only through kibi; `firm` ones need the author.

Proposals (P), research (R), tensions (T) and open questions (OQ) are undecided: don't treat them as rules.

## Read only when needed

| When you | Read first |
|---|---|
| Edit DESIGN.md, a proposal, research or the glossary | `.claude/skills/design-docs/SKILL.md` |
| Change behavior, or touch requirements and traceability | docs/dev/kibi.md |
| Write or move Go code | docs/dev/code-organization.md, docs/glossary.md |
| Write tests | docs/dev/testing.md |
| Write a docs page, or change code a page covers | docs/dev/docs.md |
| Touch anything people see: UI pages, site styling, logo, mascot, colors | docs/dev/design-system.md |
| Build or change anything a person sees or sets up: a page, a setting, a plugin's way in | docs/dev/guidance.md |
| Record HTTP fixtures | `.claude/skills/hypert-recording/SKILL.md` |
| Hit a lint failure | `.golangci.yml`: its comments give the reason for each choice |
| Hit an architecture test failure | docs/dev/code-organization.md, "Architecture tests": fix the code; the baseline only shrinks |
| Commit, open a PR, or work on CI, release or deploy | docs/dev/sdlc.md |
| Need product context | docs/DESIGN.md (decided), docs/proposals/<area>.md (not decided); read sections by ID |

## Hard rules

- No real financial data, account numbers or credentials anywhere: code, tests, recordings, logs, commits.
- Domain logic is pure functions with table tests. No `float64` for money.
- Use the glossary's domain terms exactly.
- Anything a person sees or sets up guides them: it says what is missing, why, and what they can do next.
- Never weaken lint, tests or hooks to get green, and never use `--no-verify`. Fix the cause or ask.
- Never commit to `main`.
- Use `task` for everything: `task check:commit` runs the checks your change affects (the pre-commit hook runs it and prints each step's time), `task --list` lists all targets, and `task setup` runs once per clone. Before handing work back, the affected checks pass; before it reaches `main`, CI is green on it, `task check` and the big suites included. Say which suites you didn't run. Don't call tools directly when a target exists.
