---
name: setup-matt-pocock-skills
description: Configure project guidance for an issue tracker, optional triage labels and domain documentation on explicit request.
---

## Inspect the project

Identify the authorised project and the applicable instructions. Verify the linked worktree with Git, including `git rev-parse --show-toplevel`. Check its identity against the task record. Read existing `AGENTS.md`, `docs/agents/`, glossary, architecture decisions and tracker conventions. A globally available skill implies no project configuration or permission to edit.

## Agree on the settings

Keep documented choices unless the user changes them. Resolve one open choice at a time.

1. **Tracker.** Offer the project's current tracker, local Markdown, another service, or none. Require an explicit choice before configuring one. For a remote service verify the intended owner and project read-only. Never initialise a repository, change remotes or assume that a fork's parent is the target.
2. **Triage.** Only if the project opts in, map the five states and two categories to existing labels. Keep external PR and merge request triage off unless requested. Report missing labels without creating them.
3. **Domain.** Prefer the existing glossary and architecture decision records. For multiple domains, use the root glossary map to locate each context. Preserve established names and paths.

## Prepare the project guidance

Show a draft. Write approved changes only inside the verified task worktree. Leave global instructions, installed skills and unrelated project settings alone.

- For a configured tracker, adapt one of [GitHub](issue-tracker-github.md), [GitLab](issue-tracker-gitlab.md) or [local Markdown](issue-tracker-local.md) into `docs/agents/issue-tracker.md`. For other services describe the approved workflow. Record the exact target without credentials.
- For opted-in triage, adapt [triage-labels.md](triage-labels.md) into `docs/agents/triage-labels.md`.
- Use [domain.md](domain.md) for the agreed `docs/agents/domain.md` conventions.

Keep the project `AGENTS.md` at **10 physical lines maximum**, counting headings and blanks. Reuse an existing relevant pointer or add one short conditional instruction for the approved topics. Avoid duplicate entries and preserve mandatory controls. If there is no room, return the proposed change for review. Do not overwrite existing guidance or truncate it to fit.

Verify the line count, links, scope and resulting diff. Report any missing prerequisites. Setup makes no remote changes and starts no implementation work.
