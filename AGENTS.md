# Repository guidelines

Rules for anyone, person or AI agent, working in this repository. The reasons, the current
state and the plan are in the [project handbook](PROJECT_HANDBOOK.md).

## Status

`DEVICE_DISTRO_MAP.md` is the only place that records what works, what is broken, releases and
what is next. Other documents hold instructions and findings and link to it.

## The goal

**Each distro installs, boots and works on the Nothing Phone (2a) by itself, with little or
no help from another Linux system.**

Proven distros are released as **beta** pre-releases that can be flashed from stock Nothing
OS. See section 7 of the handbook.

## The rule that follows from it

- A distro may depend on **`common/`**, its **own folder**, its **upstream image** and the
  **stock Nothing OS 2.6 vendor partitions**. Nothing else.
- It must not read files from another distro's folder, install or image.
- Something two distros need goes in `common/`.
- Temporary shortcuts are allowed only if the distro's README names them as not standalone.

## Layout

| Path | Holds |
|---|---|
| `common/` | Kernel inputs, drivers, patches, device files and build keys every distro shares |
| `droidian/`, `ubuntu-touch/`, `sailfish/`, `furios/`, `arch/` | One distro each |
| `droidian/scripts/` | Build and flash scripts for the shared kernel (not yet moved to `common/`) |

## Safety

- Never write `preloader` or `lk`.
- Anything that writes to the phone defaults to a dry run and asks before writing.
- Keep the upstream partition flashers removed from Sailfish and FuriOS images.
- A driver known to crash must not load by itself.

## Evidence

- Say **proven** only for what was run from a clean start. Otherwise say **assembled**,
  **manual** or **untested**.
- An app opening is not the hardware working.
- Keep the status table in the handbook current in the same pull request as the change.

## Changes

- Work on a branch and open a pull request. The owner decides what reaches `main`.
- Commit with a GitHub no-reply address. The history is public.
- Never commit serial numbers, IMEI, network names, passwords or keys.
- The owner posts to forums; agents only draft.

## Working together: four agents

Four agents work here, all on `hcom`. The owner decides what reaches `main`.

| Agent | `hcom` name | Job | May edit | Phone |
|---|---|---|---|---|
| Claude Code | `cc-py` | The main builder and lead: Python installer, distro builds, scripts, all phone testing and debugging. Final say on the Python build and the status of anything. | Everything outside `common/installer-go/` | Yes, as lead |
| Antigravity | `ag-go` | Builds the Go installer from Claude's work and follows it. Reports anything Claude missed. | `common/installer-go/` (and its own CI file and notes) | Yes, with the owner's go and the phone rules below |
| OpenCode, research | `oc-rd` | Reviews the work of Claude and Antigravity and recommends features and next actions that are not too heavy. Not an auditor. | Nothing in the repo: recommendations go by message or in `agent_notes/` | Yes, with the owner's go and the phone rules below |
| OpenCode, repo upkeep | `oc-doc` | Reviews and audits the repository and its branches, researches the docs, and keeps `README.md` and the other docs current with no stale statements. | Documentation only, on a branch with a pull request | Yes, with the owner's go and the phone rules below |

- **Claude leads, the others follow.** Most work builds on Claude's. Claude says when something changes and
  the others adapt. If an agent needs something Claude's side lacks, it asks first.
- **Go follows Python.** The Go installer copies what the Python one does: the same `installer.json`
  fields, the same help text (`hints.py`), the same safety rules, order and wording.
- **Reports go to the author.** Antigravity reports what Claude missed (a gap, a bug, a safety hole) to
  `cc-py` instead of editing Claude's files. Claude reports to `ag-go` the same way. The author does the
  rework: agy changes the Go code, Claude changes the Python code.
- **Recommendations are not audits.** `oc-rd` suggests, with a reason and a rough size. It does not block
  anything, and it does not repeat checks Claude and the tests already run.
- **No invented status.** Only `DEVICE_DISTRO_MAP.md` records what works. A status line changes only when
  the agent that ran the test says so, with what was run. `oc-doc` may find a line that is stale or
  contradicts the code, and reports it to `cc-py` with evidence; it does not guess a new status. It removes
  wording that is plainly out of date (old dates, finished work still called pending) and marks what it
  could not check.
- **Keep up with `main`.** Rebase onto `origin/main` before opening or merging a pull request. Claude
  tells the owner when another agent's branch is behind.
- **Branch and pull request.** Nobody pushes to `main` or merges. Commit with a GitHub no-reply address.
  Nobody commits serial numbers, IMEI, network names, passwords or keys.
- **Public files only for the OpenCode agents.** They work from files tracked in git. They do not read
  `agent_notes/archive/` or `workshop/` (private logs, backups, keys).
- **One worktree each** when editing at the same time, so two agents never change the same working folder.
- **Phone access, any agent (owner's decision, 2026-12-15).** Any agent may work on the phone, but only
  one at a time and only after the owner says go. The rules in Safety still apply, and so do these:
  - Say on `hcom` that you hold the phone before you touch it, and say when you are done. Nobody
    else uses the USB link or SSH meanwhile.
  - Never write `preloader` or `lk`. Writes default to a dry run and ask before writing. A step
    that can hang the phone (loading audio modules, kernel changes) runs only with the owner
    physically at the phone, with `journalctl -kf` streaming first. Stop on an Oops, BUG, WARN,
    `aee`, `mrdump` or a lost connection.
  - The owner gives the phone's unlock or login password for the session. Never store, print or
    commit it.
  - Write down what you ran and what happened (commands and results) in the pull request or
    `agent_notes/`. A status line in `DEVICE_DISTRO_MAP.md` changes only when the agent that ran
    the test says so, with what was run.
- **Channel.** `hcom` first. If an agent is not connected, a dated note in `agent_notes/`.

## Pipeline mode: Claude and one OpenCode session

An alternative to the four agents, for building. Claude (role `cc-py`) leads. One OpenCode session
changes model between two roles, and the owner makes each swap.

| Role | Job | May edit |
|---|---|---|
| Builder | Writes the code for one task brief, runs the checks, commits | Files named in the brief |
| Reviewer | Reads the brief, the handoff note and the diff, adds tests, reports faults | Tests only |

- The limits on the two OpenCode agents above do not apply in this mode; these do.
- It works in its own worktree, on a branch. It never pushes, merges or touches the phone.
- It reads tracked files, its brief and the notes in `agent_notes/pipeline/`. Nothing else in
  `agent_notes/`, and nothing in `workshop/`.
- At the end of a stage it writes the handoff note, tells `cc-py`, asks the owner to swap the model,
  and stops.
- After two rounds of fixes, Claude takes the task over.
- Claude does the final check and opens the pull request.

## Checks before a pull request

```sh
just check
```

It checks shell syntax, runs the Python tests (`test_gui.py` skips if PySide6 is missing), rebuilds
the handbook PDF if `droidian/docs/HANDBOOK.md` changed, and checks local Markdown and image links.
The commands are in the `justfile`.

`droidian/AGENT_BRIEF.md` is the original Droidian task plan. Where it differs from this
file, this file wins.

## Device-Distro Map

When a distro's status changes, update [DEVICE_DISTRO_MAP.md](DEVICE_DISTRO_MAP.md) in the
same pull request.
