---
name: ask-matt
description: Recommend a skill or workflow for a specific task without starting it.
---

Identify the user's immediate goal and recommend the smallest useful next step. Read only the relevant skill guide when you need details. Mention a skill by its Codex name, for example `$implement`. Let the user choose explicit-only skills. Advice here never starts a workflow, changes files or grants approval.

## From idea to implementation

1. **Clarify the goal.** Suggest `$grill-me` for discussion or `$grill-with-docs` for agreed terminology and decisions. Both use `$grilling`. For a question best answered by trying something, suggest `$prototype`.
2. **Plan large changes.** Use `$wayfinder` to map unresolved decisions spanning sessions. Once the goal is clear, `$to-spec` captures the agreed behaviour and `$to-tickets` splits it into testable slices with dependencies. A small, clear change can go straight to implementation.
3. **Build.** Recommend `$implement` for one ticket or `$implement-spec` for an entire approved set. Both use `$tdd` and `$code-review`. The latter works through dependencies sequentially in the same verified task worktree. For an authorised PR, `$pr` structures the description and evidence.
4. **Learn.** Suggest `$retro` to identify improvements to navigation, standards, checks or tooling.

See [phase boundaries](PHASE-BOUNDARIES.md) if the next step needs fresh context, independent review or a handoff.

## Other starting points

- For incoming bugs, requests and external PRs, `$triage` helps the maintainer decide what happens next. `$diagnosing-bugs` starts from a reproducible failure and adds regression coverage.
- For design, `$improve-codebase-architecture` surveys candidates, `$codebase-design` helps choose interfaces and `$domain-modeling` develops the glossary and decision records.
- For missing evidence, `$research` checks primary sources. Use `$to-questionnaire` to draft questions for someone else.
- For manual setup, `$wizard` is explicit only. It drafts a checklist that leaves sensitive actions with the person operating the service.
- For learning and communication, `$teach` builds lessons, `$wait-what` clarifies a confusing explanation and `$writing-for-agents` helps structure guidance.
- For portable context, `$handoff` records where work stopped and what the next session must verify.
- If the project needs tracker, triage or domain conventions, recommend `$setup-matt-pocock-skills`. A local discussion or supplied spec needs no tracker.
