# Codex skill catalogue

This repository contains 39 adaptations of [Matt Pocock’s skills](https://github.com/mattpocock/skills/tree/558baad362af1352fb24c7998d758ba15ed8d581/skills) at commit `558baad362af1352fb24c7998d758ba15ed8d581`. The original [MIT licence](LICENSE) and [pull request credits](engineering/pr/CREDITS.md) apply.

The repository stores the source. Checking it out does not install anything. The 27 skills in engineering and productivity are intended for Codex discovery after a separate installation. Each skill travels with its own instructions, metadata and supporting files.

- **Automatic (10).** Codex can select the skill when a request matches. For example, a failing test may trigger `diagnosing-bugs`.
- **Explicit (17).** Request the skill by name, such as `$wizard`. Its `agents/openai.yaml` sets `policy.allow_implicit_invocation` to `false`.
- **Inactive (12).** Keep these reference folders outside Codex skill directories. Their presence here does not enable them.

## What changed for Codex

- Use Codex skill references and load supporting material only when needed. Resolve bundled files from the skill folder and project files from the verified checkout.
- Respect the [project workflow](../docs/agents/workflow.md), the ten-line instruction limit and existing authority for worktrees, tracker changes, publication and cleanup.
- Require an explicit request for `wizard`. Its template is a manual checklist. Keep credentials in their original service.
- Preserve the upstream folder names for comparison. Treat inactive scripts and legacy hook examples as reference material.

## Engineering (20)

| Skill | Selection | Purpose |
| --- | --- | --- |
| [`ask-matt`](engineering/ask-matt/SKILL.md) | Explicit | Choose an appropriate skill or workflow. |
| [`code-review`](engineering/code-review/SKILL.md) | Automatic | Review changes against project standards and the agreed spec. |
| [`codebase-design`](engineering/codebase-design/SKILL.md) | Automatic | Design module interfaces and boundaries. |
| [`diagnosing-bugs`](engineering/diagnosing-bugs/SKILL.md) | Automatic | Reproduce a failure and investigate its cause. |
| [`domain-modeling`](engineering/domain-modeling/SKILL.md) | Automatic | Agree terms, glossary entries and design decisions. |
| [`grill-with-docs`](engineering/grill-with-docs/SKILL.md) | Explicit | Clarify a design and document the decisions. |
| [`implement-spec`](engineering/implement-spec/SKILL.md) | Explicit | Work through dependent tickets in one verified checkout. |
| [`implement`](engineering/implement/SKILL.md) | Explicit | Deliver an approved change from a ticket or spec. |
| [`improve-codebase-architecture`](engineering/improve-codebase-architecture/SKILL.md) | Explicit | Identify architectural changes and compare designs. |
| [`pr`](engineering/pr/SKILL.md) | Automatic | Draft a pull request with supporting evidence. |
| [`prototype`](engineering/prototype/SKILL.md) | Automatic | Resolve a design question with a small experiment. |
| [`research`](engineering/research/SKILL.md) | Automatic | Check claims against primary sources. |
| [`retro`](engineering/retro/SKILL.md) | Explicit | Review a session and propose improvements. |
| [`setup-matt-pocock-skills`](engineering/setup-matt-pocock-skills/SKILL.md) | Explicit | Configure project guidance for issues and domain terms. |
| [`tdd`](engineering/tdd/SKILL.md) | Automatic | Build behaviour through failing tests and small changes. |
| [`to-spec`](engineering/to-spec/SKILL.md) | Explicit | Turn a discussion into a reviewable specification. |
| [`to-tickets`](engineering/to-tickets/SKILL.md) | Explicit | Split work into testable tickets and identify blockers. |
| [`triage`](engineering/triage/SKILL.md) | Explicit | Classify and verify incoming issues or pull requests. |
| [`wayfinder`](engineering/wayfinder/SKILL.md) | Explicit | Map decisions, dependencies and evidence across sessions. |
| [`wizard`](engineering/wizard/SKILL.md) | Explicit | Draft a manual setup checklist without collecting secrets. |

## Productivity (7)

| Skill | Selection | Purpose |
| --- | --- | --- |
| [`grill-me`](productivity/grill-me/SKILL.md) | Explicit | Stress-test a proposal through an interview. |
| [`grilling`](productivity/grilling/SKILL.md) | Automatic | Guide a focused discussion of an unresolved decision. |
| [`handoff`](productivity/handoff/SKILL.md) | Explicit | Prepare a redacted summary for the next session. |
| [`teach`](productivity/teach/SKILL.md) | Explicit | Build lessons around a topic and practice exercises. |
| [`to-questionnaire`](productivity/to-questionnaire/SKILL.md) | Explicit | Gather information needed for a decision. |
| [`wait-what`](productivity/wait-what/SKILL.md) | Explicit | Explain the last answer with the missing context. |
| [`writing-for-agents`](productivity/writing-for-agents/SKILL.md) | Automatic | Write concise instructions and supporting references. |

## In progress (9)

| Skill | Selection | Purpose |
| --- | --- | --- |
| [`claude-handoff`](in-progress/claude-handoff/SKILL.md) | Inactive | Review a handoff to a fresh Codex session. |
| [`ea`](in-progress/ea/SKILL.md) | Inactive | Organise tasks and a dated knowledge base. |
| [`loop-me`](in-progress/loop-me/SKILL.md) | Inactive | Develop reusable workflow specifications. |
| [`perfect-docs`](in-progress/perfect-docs/SKILL.md) | Inactive | Plan a library documentation site. |
| [`setup-ts-deep-modules`](in-progress/setup-ts-deep-modules/SKILL.md) | Inactive | Review TypeScript package boundaries. |
| [`software-factory`](in-progress/software-factory/SKILL.md) | Inactive | Define tasks and services for a software workflow. |
| [`writing-beats`](in-progress/writing-beats/SKILL.md) | Inactive | Order the main ideas in a draft. |
| [`writing-fragments`](in-progress/writing-fragments/SKILL.md) | Inactive | Collect raw material for an article. |
| [`writing-shape`](in-progress/writing-shape/SKILL.md) | Inactive | Shape an article paragraph by paragraph. |

## Miscellaneous (3)

| Skill | Selection | Purpose |
| --- | --- | --- |
| [`git-guardrails-claude-code`](misc/git-guardrails-claude-code/SKILL.md) | Inactive | Review Git restrictions. The original hook is an inert reference. |
| [`migrate-to-shoehorn`](misc/migrate-to-shoehorn/SKILL.md) | Inactive | Replace unsafe test assertions with typed fixtures. |
| [`scaffold-exercises`](misc/scaffold-exercises/SKILL.md) | Inactive | Organise exercises, problems and solutions. |

## Reviewing an update

Compare each complete folder with the pinned source before adopting a new revision. Preserve the licence, credits, local adaptations and invocation choices. Follow the [project checks](../docs/agents/checks.md) and review the resulting diff before any installation.
