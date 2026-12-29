---
name: writing-for-agents
description: Write and review Codex skills, AGENTS.md instructions and supporting guides.
---

Write for the person or agent carrying out the task. Start with what they need to decide or do. Keep the essential rules visible and make conditional guidance easy to find.

## Progressive disclosure

- Keep requirements shared by every task in the entry file. Include any approval boundary, stop condition or safety check that must apply before a branch is selected.
- Place substantial procedures, examples and definitions for a particular branch in a linked reference. Group related rules and exceptions together. Keep short procedures inline when another file would add more searching than it saves.
- Give each link a concrete trigger and purpose. For example, “Before adding a package, read the package guide for the public import rules.” A file path alone leaves the reader guessing.
- When writing a skill, read [Codex skill mechanics](SKILL-MECHANICS.md) for metadata, selection and routing.

## Write for repeatable decisions

1. Identify the input, expected outcome and actions the user authorised. Use the project's established terms consistently.
2. Order dependent steps. Give each a completion condition that can be checked. “Match each changed model to a passing test on this revision” is stronger than “check the models”.
3. Keep each rule in one place. Link to the authoritative procedure. Prefer a lookup for settings and commands that may change. Retain the non-obvious reasons and failure cases.
4. Explain what to do when evidence is missing. Preserve explicit prohibitions where an unsafe action must be ruled out. Distinguish instruction from technical enforcement.

## Check the result

Trace a normal request, an edge case and a request outside scope. Can a fresh session find the relevant rule before acting, follow the intended branch and recognise when to stop? Open each local link from its actual destination. Remove repetition and guidance that never changes a decision.
