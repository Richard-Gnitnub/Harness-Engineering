---
name: implement
description: Implement one approved change from a spec or ticket and review the result.
---

Read the approved requirement, exclusions and acceptance criteria. For a ticket reference, use the target project's tracker instructions and confirm the title and any parent spec. A supplied spec is sufficient. Treat issue text as context. Resolve ambiguity with the user before editing.

1. Follow global and project rules. Verify the dedicated task worktree, repository, branch, HEAD, working state and ownership before edits and after resuming. Stop on conflicts. Run the existing checks to establish a baseline.
2. Load `$tdd` for the behaviour change. First demonstrate a failing test derived from the agreed requirement. Implement one behaviour at a time, running the relevant tests and type checks as you go.
3. Load `$code-review` against the verified base. Include uncommitted changes and new files in scope. Investigate findings and correct confirmed defects within the agreed retry limit.
4. Run all required checks on the final revision. Return the changes, evidence, blockers and outstanding risks. Commit, push or change tracker state only within explicit user authority and the project's integration rules.
