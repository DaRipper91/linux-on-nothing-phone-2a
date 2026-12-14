# rip-readme fix plan — droidian-nothing-phone-2a

**Historical plan, preserved as written.** Repository name, visibility, paths, empty checklists and pre-boot coverage gaps below describe 2026-12-12. They are not current instructions or status. See [REPORT.md](../../../REPORT.md) and the [docs index](../README.md) for the present builds and evidence.

Source audit: `.audit/rip-readme/SCRATCH.md` (2026-12-12, `readme_check.py` exit 0, 11 findings, 0 HIGH, clean pass: Yes)
Repo: ~/droidian-nothing-phone-2a
Branch: docs/readme-forge (PR #1 open against main)
Visibility: PRIVATE

This plan is ordered: truth & safety first, then wording, structure, diagrams, art. Apply in order; verify each task with its command before moving on. Rollback notes included per task.

---

## Task T1 — Add a LICENSE file (F6, LOW)

Finding: no `LICENSE`/`LICENSE.md`/`COPYING` in repo. readme_check.py flags LOW (private) — would be MED if public.

Exact change:
- Create `LICENSE` at repo root. Choose a license consistent with the derived works: the kernel packaging/fragments come from Droidian/Nothing (their own terms carry), so pick a repo-level license for the starter-kit scripts/docs (e.g. MIT or Apache-2.0) and note in `CONTRIBUTING.md` which parts fall under which terms.
- Do not relicense `kernel/` or `third_party/` contents; they keep upstream terms.

Verify command:
```bash
ls -l LICENSE
gh repo view --json licenseInfo  # expect non-null
```

Rollback: `rm LICENSE`.

---

## Task T2 — Add alt text to decorative dividers (F1, MED, polish)

Finding: five `docs/assets/divider.svg` instances have `alt=""` (readme_check.py MED). Empty alt is WCAG-correct for purely decorative images, but adding `alt="section divider"` makes the page read cleanly in text-only / assistive-tech contexts without announcing anything meaningful.

Exact change: in `README.md`, change the five divider image tags:
```diff
-  <img src="docs/assets/divider.svg" alt="" width="100%">
+  <img src="docs/assets/divider.svg" alt="section divider" width="100%">
```
Lines: README.md:27, 59, 92, 174, 325.

Verify command:
```bash
python3 -I ~/.claude/skills/rip-readme/scripts/readme_check.py ~/droidian-nothing-phone-2a --file README.md --visibility private
# expect the five "image has no alt text: docs/assets/divider.svg" MED findings to no longer appear for divider.svg
```

Rollback: revert `alt="section divider"` back to `alt=""`.

---

## Task T3 — Real-device capture note (coverage gap)

Finding: no real-device boot/telnet/SSH/Phosh capture exists yet. The mascot GIF demo note points to `docs/assets/src/demo-dry-run.tape` (safe terminal template). Device writes were NOT run (coverage gap — require physical phone + DRY_RUN=0 + YES).

Exact change:
- Keep `docs/assets/src/demo-dry-run.tape` as the safe terminal-recording template.
- In README.md "Demo note" and mascot GIF caption, add a sentence: a real boot / telnet / Phosh capture belongs here when a device is available; until then the GIF is original Signal Amber art and the .tape is a dry-run-only template.

Verify command:
- Confirm README.md references both `docs/assets/src/demo-dry-run.tape` and a real-capture path.
- Confirm `bash -n docs/assets/src/demo-dry-run.tape`-style check isn't applicable (it's a VHS tape, not shell); instead `vhs --help` confirms vhs is installed (it is).

Rollback: revert caption/note wording.

---

## Task T4 — Document device-write coverage gap (coverage gap)

Finding: `scripts/40-flash.sh` and `scripts/45-flash-stock.sh` write to the phone and could not be executed here (no physical device attached; would require `DRY_RUN=0` + typing `YES`).

Exact change: no code change — the README flash-path table already marks these "Yes — phone write" and lists abort conditions (`FLASH_SLOT == RECOVERY_SLOT`, wrong fastboot product, `preloader`/`lk` refusal). Ensure the "Hard rules, enforced in code" section remains intact.

Verify command:
```bash
grep -n "YES" README.md | grep -i "phone write\|confirm\|DRY_RUN"   # confirm rules present
./scripts/40-flash.sh   # prints guarded usage, no write
./scripts/45-flash-stock.sh   # prints guarded usage, no write
```

Rollback: none (documentation only).

---

## Findings intentionally NOT fixed

| ID | Finding | Reason |
|----|---------|--------|
| F2 | `git@github.com:...` flagged as email | False positive — it's an SSH git remote URL template, not an email. |
| F3 | `192.168.2.15` private network address | Intentional device documentation (Halium debug shell, SETUP_GUIDE.md step 7). MED only because repo is PRIVATE. |
| F4 | `10.15.19.82` private network address | Intentional device documentation (Droidian SSH, SETUP_GUIDE.md step 8). |
| F5 | img.shields.io badge images in private repo | Known trade-off; badges decorative; repo is private so not publicly fetched. |
| F7 | `docs/logs/` not in repo | Runtime artifact directory; intended not shipped. |
| F8 | `make_mascot_gif.py` "not in repo" | Checker path-resolution limitation; file exists at `docs/assets/src/make_mascot_gif.py`. |

---

## Doc suite table for this repo

| Doc | Purpose | Status |
|-----|---------|--------|
| README.md | Front page: stack, gates, quickstart, flash paths, scripts/config, repo map, agent docs, theming | Complete (redesigned) |
| docs/README.md | Documentation index | Complete |
| docs/architecture.md | Stack + invariants | Complete |
| docs/DEVICE_NOTES.md | Live bring-up record / hardware checklist | Present (unfilled until device pass) |
| docs/DOWNLOADS.md | Firmware/ROM inventory | Present |
| docs/MODULES.md | Module/vendor/kernel notes | Present |
| docs/guides/build-kernel.md | Host build path, artifacts, config diff | Complete |
| docs/guides/flash-and-recovery.md | Slot model, dry-run/YES flow, restore routes | Complete |
| docs/guides/agent-task-board.md | K/A/D task template with evidence fields | Complete |
| docs/guides/debug-log-template.md | Gate 1/boot failure capture | Complete |
| AGENT_BRIEF.md | Agent rules + K/A/D lanes + acceptance | Present (pre-existing) |
| SETUP_GUIDE.md | Ordered operator guide (gates + restore) | Present (pre-existing) |
| FILE_GUIDE.md | Per-file purpose table | Present (pre-existing, dirty worktree — excluded) |
| CONTRIBUTING.md | Contribution rules / local checks | Complete (added) |
| CHANGELOG.md | Kit change history | Complete (added) |
| LICENSE | Repo-level license | Missing — see T1 |

---

End of fix plan.
