---
name: rip-kernel-build-fix
description: Use when the user wants a focused teardown of a failed Droidian kernel package build - "rip the kernel build", "why did the kernel build fail", "fix the droidian build". A single-subject `rip-it-apart`: gathers real evidence (a failed Droidian kernel package build), runs a fixed checklist of the defect classes tools miss, names genuine strengths, gates on a critic pass, and ends in a cited fix-plan file. For a whole-repository audit use rip-it-apart; for a language-level audit use rip-lang.
allowed-tools: Read,Write,Edit,Bash,Grep,Glob,Agent
---

# rip-kernel-build-fix

`rip-it-apart`, narrowed to **a failed Droidian kernel package build**. Follow the six rules in
[PROTOCOL.md](../PROTOCOL.md): evidence over plausibility, run
don't reason, read-only target, disclose coverage gaps, strengths are unconditional, a critic gates
the plan.

## In the build team (these lines override the steps below)
- One agent, one pass, no subagents. You have about 45 minutes.
- "Target" is the kernel tree you are in. `BUILD.log` is the log named in your task.
- SCRATCH.md and the plan go in `out/.audit/rip-kernel-build-fix/`, which is not committed.
- After the critic says `Clean pass? Yes`, apply **only the tasks that fix the first real error**. List the
  rest in the plan and leave them alone.
- Packaging errors: `dh` and `dpkg-buildpackage` print their reason a few lines above `Error N`.
- You cannot run the build (no Docker in your sandbox). Say that as a COVERAGE GAP, do not claim it passes.

## Eligible fixes
A fix is **eligible** only if it makes the thing that failed work. Show which row yours is.

| Eligible | Not eligible |
|---|---|
| Add the missing build dependency in `kernel-info.mk` | Turn off the feature that needed it |
| Turn on the option a config symbol depends on | Delete the request for the symbol |
| Fix the source line the compiler names, or take the upstream commit that does | `-Wno-error` or `-w` for the whole build |
| Fix a wrong path, name or version in packaging | Edit the generated `debian/control` |
| Disable one driver this phone does not have, **saying so and citing stock** | Disable a driver stock ships |
| | Skip a signature, checksum or package check |
| | Add a download or a command the build did not need |

## PROPOSE mode
Change nothing. Answer with, in order: **Cause** (one sentence), **Evidence** (the log line number and the
file:line), **Eligible because** (the row above), **Patch** (one `diff` block with paths relative to the
kernel tree, full context lines), **Verify** (what the next build log should show), **Risk** (what this
could break). No patch is better than a guessed one: say so.

## Setup
1. Confirm the target (a failed Droidian kernel package build) exists and is reachable. State it back in one line.
2. Create `<target>/.audit/rip-kernel-build-fix/SCRATCH.md` (or use the scratchpad) with the PROTOCOL.md layout:
   Known fragile areas, 01 Recon, 02 Evidence, 03 Findings, 04 Strengths, 05 Critic pass.
3. The target is **read-only** for the whole audit. Fixes go in the plan, never in the target.

## 01 - Recon
Map what the failed Droidian kernel package build consists of, how it is built or run, which tools apply, and who depends on it.
Record every tool that is missing or unusable as a **COVERAGE GAP** now.

## 02 - Evidence (run it, do not reason about it)
Run each of these and paste the real output lines into SCRATCH.md:
1. `grep -nE 'error:|^dh: error|^E: |\*\*\* |Error [0-9]+' BUILD.log | head -20`
2. `git log --oneline -8`
3. `git diff HEAD --stat`

## 03 - Findings (fixed checklist - check every item explicitly)
- **the first real error is earlier than the last one - later lines are fallout.**
- **a host tool missing a -dev package, fixed by a build dependency and not by disabling the feature.**
- **debian/control is generated, so an edit there is lost - edit kernel-info.mk.**
- **a config option silently dropped by Kconfig because a dependency is unmet.**
- **a fix that turns off a driver, check or signature to get past the error.**
- **the same mistake also present in the kit copy of the file.**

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
Only after `Clean pass? Yes`: write `docs/plans/YYYY-MM-DD-<target>-rip-kernel-build-fix-fixes.md` as ordered
tasks (finding ID, exact change, verify command, rollback note), then coverage gaps and strengths.
