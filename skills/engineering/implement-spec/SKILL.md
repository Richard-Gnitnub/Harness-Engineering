---
name: implement-spec
description: Implement an approved spec by working through ticket dependencies in one verified task worktree.
---

Read the agreed spec, its tickets and their acceptance criteria. Use the supplied material or the approved project tracker. Confirm the set belongs to one implementation task. If the scope or ticket ownership is unclear, stop and clarify.

## Plan the order

1. List the tickets and their blockers. A ticket is ready when every prerequisite has a verified result. Flag missing dependencies and cycles. Respect other people's assignments.
2. Verify the dedicated worktree against the task record, including repository, absolute path, branch, HEAD and working state. Record the base and run baseline checks. After a handoff or compaction, recheck ownership and evidence before resuming.
3. Delegate independent read-only research or reviews where useful. Pass links to the spec, tickets, relevant evidence and the exact revision. Keep writes in the verified task checkout. Never reset, switch, duplicate or remove worktrees to reconcile a mismatch.

## Implement and review

1. Select one ready ticket. Load `$tdd` and exercise its agreed behaviour with an independent failing test before changing code. Run the relevant checks after the change.
2. Record the evidence and recompute which tickets are ready. Work sequentially in the same checkout. If unfinished tickets remain and none are ready, report the blockers.
3. Load `$code-review` for the combined diff against the base, including new files. Check coverage of the original spec as well as each ticket. Apply the project's retry limits to the whole task.
4. Run the mandatory checks on the final revision. Report each ticket's outcome and any unverified work. Only describe the spec as complete when every acceptance criterion has evidence.

Commit, publish a branch or PR, mark a draft ready, merge, comment or close tickets only when explicitly authorised for that target. Follow project integration rules and verify each requested outcome. Leave worktrees in place.
