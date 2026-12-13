---
name: rip-boot-config
description: Use when the user wants a focused teardown of whether a built Droidian kernel would boot this phone - "rip the boot config", "will this kernel boot", "check the built kernel". A single-subject `rip-it-apart`: gathers real evidence (whether a built Droidian kernel would boot this phone), runs a fixed checklist of the defect classes tools miss, names genuine strengths, gates on a critic pass, and ends in a cited fix-plan file. For a whole-repository audit use rip-it-apart; for a language-level audit use rip-lang.
allowed-tools: Read,Write,Edit,Bash,Grep,Glob,Agent
---

# rip-boot-config

`rip-it-apart`, narrowed to **whether a built Droidian kernel would boot this phone**. Follow the six rules in
[PROTOCOL.md](../PROTOCOL.md): evidence over plausibility, run
don't reason, read-only target, disclose coverage gaps, strengths are unconditional, a critic gates
the plan.

## In the build team (these lines override the steps below)
- One agent, one pass, no subagents. No phone is attached: never call adb or fastboot.
- "Target" is the kernel tree you are in. Stock values are in the reference folder named in your task.
- SCRATCH.md and the plan go in `out/.audit/rip-boot-config/`, which is not committed.
- After a clean critic pass, apply only the fixes for differences that would stop this phone booting.
  Record every other difference, with its reason, in `droidian/NOTES.md`.

## Eligible fixes
- **Eligible:** a header value, cmdline, module list entry or config option changed to match stock or a
  Halium or Droidian requirement, with both values quoted and where each was read.
- **Not eligible:** changing a value because it "looks better", removing a stock module without saying why,
  or anything that needs the phone to find out.

## Setup
1. Confirm the target (whether a built Droidian kernel would boot this phone) exists and is reachable. State it back in one line.
2. Create `<target>/.audit/rip-boot-config/SCRATCH.md` (or use the scratchpad) with the PROTOCOL.md layout:
   Known fragile areas, 01 Recon, 02 Evidence, 03 Findings, 04 Strengths, 05 Critic pass.
3. The target is **read-only** for the whole audit. Fixes go in the plan, never in the target.

## 01 - Recon
Map what the question whether a built Droidian kernel would boot this phone consists of, how it is built or run, which tools apply, and who depends on it.
Record every tool that is missing or unusable as a **COVERAGE GAP** now.

## 02 - Evidence (run it, do not reason about it)
Run each of these and paste the real output lines into SCRATCH.md:
1. `diff <(sort stock.config) <(sort out/KERNEL_OBJ/.config) | head -40`
2. `python3 -I check-fragments.py --config out/KERNEL_OBJ/.config --fragment droidian/pacman.config`
3. `find out -name '*.ko' | wc -l`

## 03 - Findings (fixed checklist - check every item explicitly)
- **boot header offsets, header version or cmdline differ from stock.**
- **a module in stock vendor_boot is neither built in nor listed in droidian/modules.load.**
- **modules.load names a .ko this build did not produce.**
- **load order differs from stock.**
- **a requested config option did not survive the merge.**
- **an option halium or droidian needs is off.**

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
Only after `Clean pass? Yes`: write `docs/plans/YYYY-MM-DD-<target>-rip-boot-config-fixes.md` as ordered
tasks (finding ID, exact change, verify command, rollback note), then coverage gaps and strengths.
