---
name: setup-ts-deep-modules
description: Inactive reference for reviewing TypeScript package boundaries with dependency-cruiser.
---

**Inactive reference.** The [configuration sample](dependency-cruiser.config.cjs) is provided for review. Review it against the target project before adapting it. This reference leaves installation, CI changes and commits to an authorised implementation task.

## Package boundaries

A deep module puts substantial behaviour behind a small interface. Use the terminology in `$codebase-design` when available. In this layout, each immediate child of the packages directory is a package. Its root files, such as `index.ts` and `client.ts`, are public entry points. All subfolders are private, including `lib/` and `tests/`.

1. External consumers import only a package's root files. Several small entry points avoid a single file that re-exports the entire implementation.
2. Implementation files can use their own package's internals.
3. Package tests access behaviour through public entry points. They can share fixtures in their own tests directory.
4. No dependency cycles are allowed.

## Review a proposed setup

- Identify the existing package manager, lockfile, packages root and dependency checks. Match the project's conventions. Confirm that packages are flat before using depth-based rules.
- Check for an existing development dependency and configuration. Preserve existing rules. When adapting the sample, set `PACKAGES_ROOT`, retain the group back-references and check compatibility with the project's TypeScript version.
- Plan a `lint:boundaries` check alongside type checking. Include consumers outside the packages directory in the scan. Keep module aliases and TypeScript settings unchanged unless separately required.
- For an approved example, use a public `index.ts`, a private `lib/impl.ts` and a `tests/example.test.ts` that exercises the public entry point.

## Verification

In an isolated test fixture, require a nonempty scan and a passing public import. Change only the test to import the private implementation. Expect the `tests-through-entrypoints` rule to fail. Restore the valid import and require another pass. Also test a cross-package private import and a dependency cycle. A zero-module result leaves the check unverified.

Keep the layout, examples and check command in the packages directory's README. In the applicable `AGENTS.md`, point readers there before adding a package or changing imports.
