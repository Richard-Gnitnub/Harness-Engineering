---
name: git-guardrails-claude-code
description: Inactive reference for assessing Git operation restrictions in Codex.
---

**Inactive reference.** The [original shell script](scripts/block-dangerous-git.sh) targets a different client. Preserve it for comparison only. Do not execute, install or register it as a Codex hook.

The source policy aimed to restrict pushes, hard resets, forced cleans, forced branch deletion and restoring an entire checkout. It checked command text. Its presence here provides no enforcement.

For a Codex policy review, identify which operations the user wants restricted, which clients should be covered and which controls already apply. Separate project scope from machine-wide policy. Record allowed and denied examples, including the expected outcome if a control fails. Require isolated verification before proposing deployment. Leave existing settings, permissions and hooks unchanged.
