---
name: to-spec
description: Turn the current discussion into a reviewable specification with agreed outcomes and test coverage.
---

## Process

1. Synthesize the conversation and the approved requirements. Inspect relevant project context as permitted. Use the project's glossary and decision records. Mark assumptions and unresolved questions clearly.
2. Identify the observable behaviour and the highest useful interface for each check. Prefer existing interfaces. Confirm any consequential uncertainty with the user.
3. Draft the specification below in chat. A supplied plan needs no tracker. If publication is requested, consult the project's tracker instructions and any applicable label mapping. Confirm the exact destination and check for an existing spec.
4. Save a local file only in the authorised task worktree. Publish or apply labels only with explicit authority for the specified target. Verify each write and return its reference. A draft alone starts no implementation.

<spec-template>

## Problem Statement

What problem does the user need to solve?

## Solution

What should the user be able to do when the change is complete?

## User Stories

Number the distinct user outcomes. For each, identify the actor, the desired behaviour and the benefit. Include exceptions and failure cases.

## Implementation Decisions

Record agreed module responsibilities, interfaces, architecture, schemas and external contracts. Separate proposals from approved decisions. Refer to any prototype that informed a choice.

## Testing Decisions

List observable acceptance criteria, independent checks, prior examples and boundary cases. State what evidence would show success and which failures must be caught.

## Out of Scope

List exclusions and preserved behaviour.

## Further Notes

Include unresolved decisions, dependencies and constraints that affect implementation.

</spec-template>
