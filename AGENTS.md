# Engineering with Codex

## Common workflow

1. **Richard defines the requirement.** Identify the scope, exclusions and expected result in clear, unambiguous language. If two interpretations could change the result, ask Richard one question and wait. Never invent a target, tolerance or approval.
2. **Start with a clean working tree.** Confirm the project, revision, applicable instructions and permitted scope. Respect registration, approval and access controls. Keep unrelated edits intact. Use a clean authorised workspace or stop if work cannot be isolated. Identify the required checks and run existing regressions before editing.
3. **Write the test first.** Derive expected results from the agreed requirement or an independent reference. If there are no tests, start with one for this requirement. Confirm it detects missing or plausibly faulty behaviour for the expected reason. An expected failure here uses no retry. Keep each test and defect case for future regressions.
4. **Implement the change.** Use only permitted tools, files and imports. Reuse existing code and keep interfaces small. If generated output breaks the specification, fix the generator and regenerate. Resolve specification gaps with Richard. Preserve agreed requirements, references and tests unless he authorises a change. Never weaken a check to make a change pass.
5. **Verify the revision.** Run all mandatory checks after each attempt. Test boundaries and check that deliberate faults in an isolated copy are detected. Count one implementation and its checks as one attempt, even if several checks fail.
   - Retry only if every failure is a confirmed implementation defect that can be corrected within scope. Return to step 4 at most twice per task. The initial attempt plus two retries gives three attempts in total.
   - Stop and report if a required check cannot run, evidence is missing, any cause is unclear, a fix exceeds scope, permission is insufficient or the third attempt fails. Preserve the evidence and identify the decision or input needed.
6. **Return verified work to Richard.** Require a nonempty set of tests and fresh passing evidence for every mandatory check on the exact revision returned. Summarise changes, revision, commands, tool versions, results and remaining risks. Separate PASS, FAIL, BLOCKED and NOT RUN. The workflow ends here. Follow separate project rules for review, merge, publication, release and manufacturing.

## Project checks

These checks cover this documentation project. When adopting the workflow elsewhere, replace this section with that project’s commands, pass criteria and evidence. Preserve stricter controls.

- **Files and links.** Run `sha256sum README.md AGENTS.md engineering-pipeline.svg` from the root. All three files must be present. Render the README and confirm its local links open the named files.
- **Diagram.** Run `python3 -c "import xml.etree.ElementTree as ET; ET.parse('engineering-pipeline.svg')"`. Require a successful parse. Inspect the rendered image at README width. All labels must fit. Only the correction path may return to step 4.
- **Agreement.** Compare the six stages with this file. Confirm the reference key beneath the diagram covers laws 1 through 12 once each. Trace an unclear requirement, a first test in an empty project, a blocked check and three failed attempts. Check that only verified work reaches step 6.
- **Evidence.** Return the file hashes, tool versions, render inspection and results of each walkthrough. Record skipped and blocked checks explicitly.
