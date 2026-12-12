---
name: rip-patch-review
description: Use when the user wants a focused teardown of an agent's diff before it is merged - "rip this patch", "review the team diff", "approve or reject this change". A single-subject `rip-it-apart`: gathers real evidence (an agent's diff before it is merged), runs a fixed checklist of the defect classes tools miss, names genuine strengths, gates on a critic pass, and ends in a cited fix-plan file. For a whole-repository audit use rip-it-apart; for a language-level audit use rip-lang.
allowed-tools: Read,Write,Edit,Bash,Grep,Glob,Agent
---

# rip-patch-review

`rip-it-apart`, narrowed to **an agent's diff before it is merged**. Follow the six rules in
[PROTOCOL.md](../PROTOCOL.md): evidence over plausibility, run
don't reason, read-only target, disclose coverage gaps, strengths are unconditional, a critic gates
the plan.

## In the build team (these lines override the steps below)
- You can only read. Do not create files: run the stages in your head and report inline.
- The diff is in your prompt and the build log is in the folder you were given. Evidence is `file:line`.
- **The first line of your answer is `APPROVE` or `REJECT`, alone.** Then: findings, one strength,
  coverage gaps, and the critic verdict. No fix-plan file.
- Reject for: a disabled check or signature, a change that misses the first real error, or anything that
  writes to a phone. Note smaller problems but do not reject for them.

## Eligible fixes
Approve only an eligible one, as `rip-kernel-build-fix` lists them. Go through **every** `+` and `-` line:
what it does, and why it is needed for this error. One line you cannot explain is a REJECT.

## Setup
1. Confirm the target (an agent's diff before it is merged) exists and is reachable. State it back in one line.
2. Create `<target>/.audit/rip-patch-review/SCRATCH.md` (or use the scratchpad) with the PROTOCOL.md layout:
   Known fragile areas, 01 Recon, 02 Evidence, 03 Findings, 04 Strengths, 05 Critic pass.
3. The target is **read-only** for the whole audit. Fixes go in the plan, never in the target.

## 01 - Recon
Map what the agent's diff before it is merged consists of, how it is built or run, which tools apply, and who depends on it.
Record every tool that is missing or unusable as a **COVERAGE GAP** now.

## 02 - Evidence (run it, do not reason about it)
Run each of these and paste the real output lines into SCRATCH.md:
1. `git diff main...BRANCH`
2. `grep -n ERROR BUILD.log`

## 03 - Findings (fixed checklist - check every item explicitly)
- **the diff does not address the first real error in the log.**
- **a driver, check or signature verification is disabled to get past a failure.**
- **files changed that the task did not call for.**
- **generated files edited instead of their source.**
- **a claim in NOTES or the commit message that nothing in the diff or log supports.**
- **anything that would write to a phone.**

Each finding uses the PROTOCOL.md format with a command+output line or `file:line` as evidence. A
heuristic or tool hit is a LEAD until you have opened the source or reproduced it.

## 04 - Strengths
Run regardless of how much stage 03 found. Name genuinely good, non-obvious decisions with a
citation each, so the fixer knows what not to break.

## 05 - Critic pass
Re-read SCRATCH.md against the critic checklist in PROTOCOL.md: every VERIFIED finding has a
citation, no fact rests on a heuristic alone, all coverage gaps are carried forward, severity is
justified by usage, strengths exist. End with `Clean pass? Yes` or `Clean pass? No`; on No, fix the
gaps and re-run the critic once.

## 06 - Fix plan
Only after `Clean pass? Yes`: write `docs/plans/YYYY-MM-DD-<target>-rip-patch-review-fixes.md` as ordered
tasks (finding ID, exact change, verify command, rollback note), then coverage gaps and strengths.
