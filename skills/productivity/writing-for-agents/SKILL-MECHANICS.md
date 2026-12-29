# Codex skill mechanics

Use the [Codex skills documentation](https://learn.chatgpt.com/docs/build-skills) to check the behaviour of the target client.

## Name and description

Give the folder and its `SKILL.md` the same descriptive, lowercase, hyphenated name. Start the file with YAML frontmatter.

```yaml
---
name: review-imports
description: Check package boundaries when reviewing changes to imports.
---
```

Both fields are required. A descriptive name matters because some clients initially show the model only names and locations. Codex reads the full guide when selected. Keep the main workflow in that guide and link branch-specific references relative to its directory.

## Invocation

By default, Codex can select a matching skill automatically. Users can also name it explicitly as `$review-imports`. When the user wants explicit selection only, preserve the description and set this policy in the skill's `agents/openai.yaml`.

```yaml
policy:
  allow_implicit_invocation: false
```

Preserve existing interface and dependency settings. The optional `interface.short_description` is picker text. Invocation policy controls selection only. Installing a skill does not grant permission to perform the actions it describes. Keep inactive source copies outside discovery directories.

## Split or route

Create a separate skill when people need to request that workflow on its own. Put shared detail in a reference accessible from every installed location that needs it. Avoid links that depend on how a source repository groups skills.

A router can recommend a relevant `$skill-name` and tell the user when to select it. Respect explicit-only selection and handle missing skills without launching another client. Check selection with one matching request, one near miss and an explicit request. Test the actual installed layout before claiming it works.
