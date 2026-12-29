# Project checks

Run from the verified project root. These checks apply to Harness Engineering. For another project, keep its stricter controls and record its own commands, pass criteria and evidence here.

- **README.** Run `sha256sum README.md AGENTS.md engineering-pipeline.svg`. Render the README and confirm it contains only the title, a brief overview of the Codex skills and instructions, the updates link and the dark workflow diagram. Follow the updates link to [roadmap issue #4](https://github.com/Richard-Gnitnub/Harness-Engineering/issues/4).
- **Diagram.** Run `python3 -c "import xml.etree.ElementTree as ET; ET.parse('engineering-pipeline.svg')"`. Confirm the README displays this SVG at a readable size with no clipped labels. Only the correction path may return to step 4. Check that the alt text explains when to ask for clarification, retry up to twice, stop and report, or return verified work.
- **Workflow.** Compare the six stages with [the workflow](workflow.md) and the root instructions. Trace an unclear requirement, a first test in an empty project, a blocked check and three failed attempts. Check that only verified work reaches step 6.
- **GoLand.** Run `git check-ignore -v --no-index .idea/workspace.xml` and confirm the root `.gitignore` supplies the `/.idea/` rule. Run `git ls-files -- .idea/` and expect no output. Leave local IDE files in place.
- **Evidence.** Return the file hashes, tool versions, render inspection and results of each walkthrough. Record skipped and blocked checks explicitly.

## Skill collection

- Run `go test -count=1 -race ./...` and `go test -count=1 -race -tags trial ./...`. Run `go vet ./...` and `go vet -tags trial ./...`. Both suites must pass, including the inventory and instruction checks.
- Validate frontmatter and YAML against the [recorded skill groups](../../skills/SOURCE.md). Check that every name matches its directory, all bundled links resolve, the 17 explicit skills disable implicit invocation and exactly 10 active skills allow it. Review changes to scripts as text before any execution. Confirm that a changed policy, a missing skill and an eleventh instruction line each fail in isolated copies.
- Before installation, compare each new instruction file and its procedures with the previous rules. Count all lines including headings and blanks. Check resumption, conflicting ownership and missing guidance. An affected operation must stop if authority, ownership or required guidance cannot be established.

## Global installation checks

These additional checks apply when deploying to the user skills directory. Repository integration leaves the user profile and Desktop unchanged.

Use temporary user and Codex homes without live credentials. Test a normal setup question, a debugging question and an explicit `$wizard` outline. Inspect the instructions actually loaded. Use harmless requests without secrets or writes. Confirm the same 27 skills appear once each across two projects, the 12 inactive names are absent, and unrelated skills remain available. Record Desktop and CLI results separately. A backend probe alone does not prove Desktop behaviour.

Install only from an approved revision. Check destinations and overrides, back up affected files privately and refuse conflicting names. Rehearse restoration before changing the live setup. Verify fresh sessions after installation. On failure restore the recorded files, preserving later edits for review. Do not activate the worktree trial, change hooks or edit unrelated projects during this process.
