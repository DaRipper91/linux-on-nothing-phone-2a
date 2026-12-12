# rip-it-apart lens protocol (the shared base)

Every focused rip (`rip-lang`, `apk-build-rip`, `ui-rip`, ...) is `rip-it-apart` narrowed to one
subject. The subject changes; these rules do not. `rip-skill-creator` stamps new lenses from this
file and `ripped-apart` grades skills against it.

## The six rules
1. **Evidence beats plausibility.** A finding cites a command and its real output line, a
   `file:line` you opened, a screenshot region, or a table value. "Looks like" is a lead, not a finding.
2. **Run it, don't reason about it.** If a tool, test, or repro could settle a claim, run it. A claim
   you were able to test and did not is a defect in the audit.
3. **Read-only target.** The audit never edits the thing it audits. Fixes go in the plan.
4. **Disclose coverage.** Missing tool, skipped test, unreachable device, truncated output: each is
   written down as a COVERAGE GAP. Silence never means "clean".
5. **Strengths are unconditional.** Find what is genuinely good and non-obvious, even in a wreck.
   It keeps the report honest and tells the fixer what not to break.
6. **A critic gates the plan.** Before any fix plan is written, a separate pass re-checks every
   finding for missing citations and unverified claims. Plan only after `Clean pass? Yes`.

## Scratch file layout
`<target>/.audit/<lens>/SCRATCH.md` (or the session scratchpad for one-offs):

```markdown
# <lens> audit - <target> - <date>
## Known fragile areas / intent   (what the owner already suspects, spec, acceptance criteria)
## 01 Recon                       (what it is, how it is built/run, what tools apply)
## 02 Evidence                    (raw command output, tool results - the ground truth)
## 03 Findings                    (checklist hunt, each finding in the format below)
## 04 Strengths
## 05 Critic pass                 (ends with "Clean pass? Yes|No")
```

## Finding format
```
### <LENS>-<n>  <short title>            severity: critical|high|med|low   status: VERIFIED|LEAD|REFUTED
- Claim:     one sentence, falsifiable
- Evidence:  `command` -> "exact output line"   |   path/file.ext:LINE   |   screenshot region
- Impact:    who/what breaks, how often (use callers/usage to scale severity)
- Fix:       concrete change, smallest that works
- Verify:    the command that proves the fix worked
```
Severity: **critical** data loss / security hole / won't build or boot; **high** wrong behaviour in a
common path; **med** wrong in an edge path or costly to maintain; **low** polish. A bug in code
nothing calls is lower than the same bug on a hot path.

## Critic checklist (stage 5)
- Every VERIFIED finding has a command+output or file:line. No citation -> demote to LEAD.
- No claim stated as fact that rests on a heuristic grep hit alone.
- Every COVERAGE GAP from stages 1-3 is carried into the report.
- Severity is justified by usage, not by how alarming the pattern sounds.
- At least one genuine strength recorded.
- Nothing in the findings was "fixed" in the target during the audit.

## Fix plan (final deliverable, never a chat summary)
`docs/plans/YYYY-MM-DD-<target>-<lens>-fixes.md`: ordered tasks, each = finding ID, exact change,
verify command, and a rollback note. Group by severity; list COVERAGE GAPS and strengths at the end.
