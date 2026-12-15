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

## Working together: Claude and Antigravity

Two agents work here. The owner decides what reaches `main`.

| | Claude | Antigravity (agy) |
|---|---|---|
| Builds | The Python installer (`common/installer/`), the distro builds and scripts | The Go installer (`common/installer-go/`) |
| Phone | The only one that tests, debugs or writes to the phone | Never touches the phone |
| Final say | The Python build, the phone testing and debugging, and the installer's behaviour | Nothing alone: the Go build follows Claude's build |

- **Go follows Python.** The Go installer copies what the Python one does: the same
  `installer.json` fields, the same help text (`hints.py`), the same safety rules, order and wording. When
  Python changes, Claude says so and agy mirrors it. If Go needs something Python lacks, ask first.
- **Audit both ways.** Each agent may review the other's work and report findings by message
  (`hcom`) or in `agent_notes/`. The author of a build does the rework on it: agy changes the Go code,
  Claude changes the Python code. A reviewer does not edit the other's files.
- **Keep up with `main`.** Rebase onto `origin/main` before opening or merging a pull request. Claude
  tells the owner when agy's branch is behind.
- **Channel.** `hcom` when both are connected (`hcom start`), otherwise a dated note in `agent_notes/`.
- **One worktree each.** agy works in its own worktree and only touches `common/installer-go/` (plus its own
  workflow and notes) unless the owner agrees.

## Checks before a pull request

```sh
for f in $(git ls-files '*.sh'); do case "$(head -1 "$f")" in *bash*) bash -n "$f";; *) sh -n "$f";; esac; done
python3 furios/test_extract.py
python3 common/installer/test_core.py
python3 common/installer/test_gui.py   # skips if PySide6 is missing
(cd ubuntu-touch/tweaks && python3 test_aptpick.py)
python3 droidian/docs/build_handbook_pdf.py   # only if droidian/docs/HANDBOOK.md changed
```

Local Markdown and image links must all resolve.

`droidian/AGENT_BRIEF.md` is the original Droidian task plan. Where it differs from this
file, this file wins.

## Device-Distro Map

When a distro's status changes, update [DEVICE_DISTRO_MAP.md](DEVICE_DISTRO_MAP.md) in the
same pull request.
