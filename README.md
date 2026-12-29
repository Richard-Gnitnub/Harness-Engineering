# Harness Engineering

Richard defines the requirement. Codex follows the project’s [AGENTS.md](AGENTS.md), tests the change and returns the work with evidence for that revision.

![Six stages of engineering with Codex. Ask Richard if the requirement is unclear. Start clean, test first, implement and verify. Only a confirmed defect can loop back to implementation, at most twice. Return verified work to Richard.](engineering-pipeline.svg)

## Reference key

These links go to the twelve laws in [Kantan Coding’s video](https://www.youtube.com/watch?v=ij3yt5rBbyM). The six stages, Richard’s role and the two-retry limit are choices for this workflow.

| Pipeline stage | Law | How to apply it |
| --- | --- | --- |
| Throughout | [9 · Concise instructions](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=1017s) | Keep the rules short and specific to the project. |
| 2 · Prepare | [1 · Tool access](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=76s) | Use only the tools and permissions the task needs. |
| 2 · Prepare | [4 · Clean working tree](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=331s) | Keep existing work separate from the change. |
| 2, 4 · Prepare and edit | [3 · Boundaries](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=232s) | Respect protected files and restrict imports across components. |
| 3 · Test first | [8 · Testable requirements](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=903s) | Turn each critical requirement into a check that can fail. |
| 3, 5 · Test and verify | [7 · Independent tests](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=648s) | Vary inputs, test deliberate faults and retain defect cases. |
| 4 · Implement | [2 · Duplication](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=117s) | Look for existing code before adding another copy. |
| 4 · Implement | [5 · Simple interfaces](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=407s) | Put operations that must run in order behind one tested call. |
| 4 · Implement | [6 · Regeneration](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=532s) | Fix the generator if it breaks the specification. Resolve any gap in the specification with Richard before regenerating. |
| 5 · Verify | [10 · Type safety](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=1081s) | Run the project’s type checks. |
| 5 · Verify | [11 · Automated feedback](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=1196s) | Run the project’s tests and automated quality and security checks. |
| 5 · Verify | [12 · Retry limits](https://www.youtube.com/watch?v=ij3yt5rBbyM&t=1321s) | Stop when the cause is unclear or the retry budget is spent. |

## Use the workflow in a project

The [project instructions](AGENTS.md) fit within ten lines. When adopting this workflow, allow up to ten lines each for the global and project files, including headings and blank lines. Keep mandatory decisions there. Read the [six stages](docs/agents/workflow.md) and [project checks](docs/agents/checks.md) before implementation. Migrate each project when work resumes. Map every existing rule to its new home and retain stricter controls.

### Codex skills

The [skill catalogue](skills/SOURCE.md) lists all 39 adaptations. Checking out this repository does not install them. Of the 27 eligible for installation, Codex can select 10 automatically and 17 require an explicit request. The other 12 remain inactive. For example, Codex can select `diagnosing-bugs` for a regression. An ordinary setup question leaves `wizard` idle. Requesting `$wizard` loads its guide without authorising secret handling.

After installation, Codex discovers the approved folders in `~/.agents/skills/`. It reads selected guides and follows their supporting references as needed. Project approvals and worktree rules still apply. The [worktree controller](WORKTREES.md) remains an isolated trial.

### Start with one requirement

“Keep my settings” leaves two details open. Codex asks Richard which setting must persist and when to check it. Work waits for his answer.

> After I select millimetres, save the project and reopen it, the unit selector must still show millimetres.

Codex starts with a project set to inches, selects millimetres, saves, closes and reopens it. The test must detect a lost selection. If reopening fails because a dependency is missing, the test has exposed a setup problem. Resolve that before treating the failure as evidence of the missing behaviour.

With no existing tests, start with this one. Keep it when adding the next requirement. Use independent expected results even when the checks differ between projects.

| Project | Independent check | Evidence to return |
| --- | --- | --- |
| CAD generator | Use the approved drawing’s hole diameter and tolerance. Reject missing and out-of-tolerance holes. Reopen and recompute the saved model, then check the affected fit. | Drawing revision, measured dimensions, clearance and regression results. |
| Software library | If a public function accepts integers from 1 to 100, check that 1 and 100 pass and 0 and 101 are rejected. Confirm that allowing 101 breaks the test. | Inputs, expected and actual results, and the project’s regression report. |

## When checks fail

| Result | Codex action |
| --- | --- |
| The first test detects the missing behaviour for the expected reason | Start implementation. This failure uses no retry. |
| Every failure is a confirmed implementation defect that can be fixed within scope | Correct the defects and rerun all required checks. Allow at most two retries per task. Several failures in one run count as one attempt. |
| A check cannot run, evidence is missing, any cause is unclear, a fix exceeds scope or the third attempt fails | Stop and report the results and blocker to Richard. |
| Every required check passes on the revision being returned | Return the change and its evidence to Richard. |

Report **PASS** for a check that met its criteria, **FAIL** for a check that ran and missed them, **BLOCKED** for a check prevented by a known obstacle and **NOT RUN** for any other unexecuted check. An empty suite or an earlier revision’s results cannot establish success.

Review, merge, publication, release and manufacturing decisions remain with the project owner.
