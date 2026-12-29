---
name: wizard
description: On explicit request, draft a Bash checklist for manual setup, migration or other steps a person must perform.
---

## Scope the stages

Identify the intended result and the approved target. Use project documentation, public examples and variable names. Never open secret files, collect secret values or ask for credentials. Keep browser sign-in and sensitive entries in the service's own interface.

List the manual steps in dependency order, the destination for each step and the visible sign of success. Confirm the order and any irreversible steps with the user. Check current documentation for unfamiliar screens.

## Write the guide

Use [template.sh](template.sh) as a passive checklist. If file creation is authorised, work in the verified task worktree. Otherwise provide a draft in chat. For each stage, supply a short title and a literal instruction. Give the user the verified destination and what to check there. Use single-quoted literal text with correct Bash escaping.

The checklist only displays instructions and waits for confirmation. It must never open URLs, run administrative commands, collect values, change files, update services or submit data. Keep irreversible actions with the user.

## Verify and hand off

Inspect the stages against the agreed steps. Check the generated script with `bash -n` and, if available, ShellCheck. Do not run it for the user. Explain how to inspect the file, start it with Bash and stop without continuing. Report separately which steps the user has confirmed. Generating the checklist does not confirm completion.
