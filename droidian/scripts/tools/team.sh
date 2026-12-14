#!/usr/bin/env bash
# team.sh — unattended kernel build with an agent team, run by droidian-team.timer.
#
#   build -> (fails) codex, claude and opencode each propose a patch, read-only
#         -> codex reads all of them and ranks two
#         -> the first is applied byte for byte, claude reviews it, build again
#         -> same error again: it is reverted and the second is tried
#   build -> (works) opencode and codex do the porting tasks -> final build -> stop
#
# Stops itself after MAX_ROUNDS rounds of proposals or one good final build.
# Every agent runs inside box(): only the kernel tree and its own settings are
# writable, and Docker, SSH keys and the desktop session are hidden. That matters:
# this user is in the docker group and has passwordless sudo.
set -uo pipefail
export PATH="$HOME/.local/bin:/usr/local/bin:/usr/bin"

W="${WORK_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)/workshop}"; K="$W/kernel/nothing/pacman"; T="$W/team"; REF="$W/stock/ref"
KIT="$HOME/nothing-2a-linux"; MAIN=droidian; MAX_ROUNDS=4
RIP="$KIT/team/skills"   # rip-it-apart versions of the skills the team uses
TOOLS="$W/team-tools"   # third-party checker and skill, pinned in VERSIONS
mkdir -p "$T/logs"
exec 9>"$T/lock"; flock -n 9 || exit 0

say() { printf '%s %s\n' "$(date '+%F %T')" "$*" >>"$T/REPORT.md"; }
finish() {
  say "FINISHED: $*"; echo "$*" >"$T/FINISHED"
  systemctl --user disable --now droidian-team.timer >/dev/null 2>&1
  exit 0
}
[[ -f "$T/FINISHED" ]] && exit 0
g() { git -C "$K" -c core.hooksPath=/dev/null "$@"; }

box() { # <command...>
  local binds=() d
  for d in .codex .claude .claude.json .gemini .cache .config/opencode .local/share/opencode .local/state/opencode; do
    binds+=(--bind-try "$HOME/$d" "$HOME/$d")
  done
  local kbind=--bind
  [[ -z "${RO:-}" ]] || kbind=--ro-bind
  bwrap --ro-bind / / --dev /dev --proc /proc --tmpfs /tmp \
    --tmpfs "$HOME/.ssh" --tmpfs /run/user --ro-bind /dev/null /run/docker.sock \
    "${binds[@]}" "$kbind" "$K" "$K" --unshare-pid --die-with-parent --chdir "$K" \
    -- timeout 45m "$@"
}

SK="$HOME/.claude/skills"   # read by path, so every agent can use them
RULES="You are porting Droidian to the Nothing Phone (2a). Read $KIT/AGENT_BRIEF.md first and follow its rules.
Edit only files inside $K. Never touch a phone, never flash, never push to a remote.
Stock reference data taken from the Nothing OS 2.6 images is in $REF. Do not commit; the runner commits.
Use a skill only if the task names one."

# Run one agent on its own branch, have Claude review the diff, merge if approved.
change() { # <name> <agent: codex|opencode> <task>
  local name="$1" agent="$2" prompt="$RULES

TASK: $3" branch log new before verdict
  branch="team/$name-$(date +%H%M%S)-$RANDOM"; log="$T/logs/${branch#team/}.log"
  g checkout -q -b "$branch" "$MAIN" || { say "$name: could not branch"; return 1; }
  before="$(g ls-files -o --exclude-standard | sort)"
  say "$name: $agent working (log $log)"
  case "$agent" in
    codex)    box codex exec --sandbox workspace-write -C "$K" "$prompt" >"$log" 2>&1 </dev/null ;;
    opencode) box opencode run "$prompt" >"$log" 2>&1 </dev/null ;;
  esac
  say "$name: $agent exited $?"
  # Keep the rip skill's notes: the next build can clean out/.
  [[ -d "$K/out/.audit" ]] && cp -r "$K/out/.audit" "${log%.log}.audit"
  new="$(comm -13 <(printf '%s\n' "$before") <(g ls-files -o --exclude-standard | sort) | grep -v '^out/')"
  g add -u
  [[ -z "$new" ]] || printf '%s\n' "$new" | g add --pathspec-from-file=-
  if g diff --cached --quiet; then
    say "$name: no changes"; g checkout -q "$MAIN"; g branch -q -D "$branch"; return 1
  fi
  review_merge "$name" "$agent" "$3" "$branch" "$log"
}

# Commit what is staged on <branch>, have Claude review it, merge if approved.
review_merge() { # <name> <author> <task> <branch> <log>
  local name="$1" agent="$2" task="$3" branch="$4" log="$5" verdict
  g commit -q -m "team($name): changes by $agent"
  verdict="$( { printf '%s\n\nReview this diff against the task: %s\nFollow %s.\nAnswer APPROVE or REJECT alone on the first line, then your reasons.\n\n' "$RULES" "$task" "$RIP/rip-patch-review/SKILL.md"
               g diff "$MAIN...$branch" | head -c 150000; } |
             box claude -p --model sonnet --tools "Read,Grep,Glob" --add-dir "$T/logs" "$KIT" "$SK" "$TOOLS" \
               --settings '{"disableAllHooks":true}' --strict-mcp-config 2>&1 )"
  printf '%s\n' "$verdict" >"${log%.log}.review"
  g checkout -q "$MAIN"
  if [[ "$(grep -m1 -oE '^\**(APPROVE|REJECT)' <<<"$verdict" | tr -d '*')" == APPROVE ]]; then
    g merge -q --ff-only "$branch" && say "$name: approved and merged"
  else
    say "$name: not approved, left on branch $branch (see ${log%.log}.review)"; return 1
  fi
}

# The first real error, with numbers blanked so two runs can be compared.
first_error() { # <build log>
  grep -m1 -E 'fatal error:|error:|^dh: error|^E: |^make.*\*\*\*' "$1" | sed 's/[0-9]\+/N/g'
}

# Read-only proposals from every model. $1 = proposal folder, $2 = build log.
propose() {
  local dir="$1" blog="$2" m prompt
  prompt="$RULES

TASK: The kernel build failed. The log is $blog. Follow $RIP/rip-kernel-build-fix/SKILL.md in PROPOSE mode:
change nothing, find the first real error, search the tree (and the web if you can) and answer with the
cause, your evidence, and ONE fenced \`\`\`diff block that \`git apply\` accepts from the kernel tree root.
Earlier attempts that did not work: $(tail -n 8 "$T/tried.txt" 2>/dev/null || echo none)"
  for m in codex claude opencode; do   # one at a time
    say "propose: $m working"
    case "$m" in
      codex)    RO=1 box codex --search exec --sandbox read-only -C "$K" "$prompt" </dev/null >"$dir/$m.md" 2>"$dir/$m.log" ;;
      claude)   RO=1 box claude -p "$prompt" --model sonnet --tools "Read,Grep,Glob,WebSearch" --allowedTools WebSearch \
                  --add-dir "$T/logs" "$KIT" "$SK" "$TOOLS" --settings '{"disableAllHooks":true}' --strict-mcp-config \
                  </dev/null >"$dir/$m.md" 2>"$dir/$m.log" ;;
      opencode) RO=1 box opencode run "$prompt" </dev/null >"$dir/$m.md" 2>"$dir/$m.log" ;;
    esac
    awk '/^```(diff|patch)/{f=1;next} /^```/{if(f)exit} f' "$dir/$m.md" >"$dir/$m.patch"
    if [[ ! -s "$dir/$m.patch" ]]; then say "propose: $m gave no patch"
    elif g apply --check --recount "$dir/$m.patch" 2>"$dir/$m.check"; then say "propose: $m patch applies"
    else say "propose: $m patch does not apply"; fi
  done
}

# Codex reads every proposal and names the two it trusts most. Sets PICKS.
choose() { # <dir> <build log>
  local dir="$1" blog="$2" list="" m
  for m in codex claude opencode; do
    [[ -s "$dir/$m.md" ]] || continue
    list+="
$m: $dir/$m.md ($(wc -l <"$dir/$m.md") lines, sha256 $(sha256sum "$dir/$m.md" | cut -c1-16)); patch $dir/$m.patch ($(wc -c <"$dir/$m.patch") bytes, $([[ -s "$dir/$m.patch" && ! -s "$dir/$m.check" ]] && echo applies || echo "missing or does not apply"))"
  done
  [[ -n "$list" ]] || return 1
  RO=1 box codex exec --sandbox read-only -C "$K" "$RULES

TASK: The build failed; log $blog. Review these fix proposals. Change nothing.$list
Read every proposal and patch file from the first byte to the last, never a summary or a head of it. For each
changed line in each patch, write the line, what it does, and whether it is an eligible fix under
$RIP/rip-kernel-build-fix/SKILL.md. Check each claim against the log and the tree. Prefer a correct fix that
does not apply cleanly over a wrong one that does. End with exactly two lines, naming two different models:
FIRST: <codex|claude|opencode>
SECOND: <codex|claude|opencode|none>" </dev/null >"$dir/choice.md" 2>"$dir/choice.log"
  PICKS=()
  for m in $(grep -E '^(FIRST|SECOND): *(codex|claude|opencode)' "$dir/choice.md" | tail -2 | awk '{print $2}'); do
    [[ -s "$dir/$m.md" ]] && PICKS+=("$dir/$m")
  done
  ((${#PICKS[@]}))
}

# Apply one proposal. The patch goes in byte for byte; if git cannot apply it,
# codex implements that proposal and nothing else.
try_fix() { # <proposal path without extension>
  local p="$1" m branch log task
  m="${p##*/}"; branch="team/fix-$m-$(date +%H%M%S)-$RANDOM"; log="$T/logs/${branch#team/}.log"
  task="Fix the first error of the failed build with the proposal in $p.md."
  say "trying the $m proposal ($p.md)"
  g checkout -q -b "$branch" "$MAIN" || { say "$m: could not branch"; return 1; }
  if [[ -s "$p.patch" ]] && g apply --index --recount "$p.patch" 2>"$log"; then
    review_merge "fix-$m" "$m" "$task" "$branch" "$log"
  else
    g checkout -q "$MAIN"; g branch -q -D "$branch"
    change "fix-$m" codex "$task Its patch does not apply: make exactly the change it describes, nothing more."
  fi
}

fix_failed_build() { # <build log>
  local blog="$1" sig dir second
  sig="$(first_error "$blog")"
  second="$(cat "$T/second" 2>/dev/null)"; rm -f "$T/second"
  if [[ -n "$second" && -n "$sig" && "$sig" == "$(cat "$T/errsig" 2>/dev/null)" ]]; then
    echo "first choice did not fix: $sig" >>"$T/tried.txt"
    say "same error again: reverting the first choice, trying the second"
    if [[ "$(g rev-parse HEAD)" == "$(cat "$T/applied" 2>/dev/null)" ]]; then g revert --no-edit HEAD >/dev/null; fi
    try_fix "$second" && return 0
    say "second choice was not merged"
  fi
  ((round >= MAX_ROUNDS)) && finish "still failing after $round rounds of proposals; last log $blog"
  round=$((round + 1)); echo "$round" >"$T/round"
  dir="$T/logs/round$round-$(date +%H%M%S)"; mkdir -p "$dir"
  say "round $round of $MAX_ROUNDS: proposals in $dir"
  propose "$dir" "$blog"
  choose "$dir" "$blog" || { say "no usable proposal"; return 1; }
  say "ranked: ${PICKS[*]##*/}"
  echo "$sig" >"$T/errsig"
  if try_fix "${PICKS[0]}"; then
    g rev-parse HEAD >"$T/applied"
    [[ -z "${PICKS[1]:-}" ]] || echo "${PICKS[1]}" >"$T/second"
  elif [[ -n "${PICKS[1]:-}" ]]; then
    try_fix "${PICKS[1]}"
  fi
}

g checkout -q "$MAIN" || finish "cannot check out $MAIN"
phase="$(cat "$T/phase" 2>/dev/null || echo build)"
round="$(cat "$T/round" 2>/dev/null || echo 0)"
blog="$T/logs/build-$(date +%Y%m%d-%H%M%S).log"
say "build ($phase, $round failed so far): $blog"

if (cd "$KIT" && DRY_RUN=0 ./scripts/30-build-kernel.sh) >"$blog" 2>&1; then
  say "build succeeded"
  rm -f "$T/second" "$T/errsig"
  [[ "$phase" == final ]] && finish "kernel built; images in $W/images, packages in $W/packages"
  change modules opencode "Fill droidian/modules.load for this kernel. Compare $REF/stock-modules.load and \
$REF/stock-vendor_boot-modules.txt with the .ko files the build produced under out/. Keep the stock order, \
list only modules that exist in this build, and write a short note of any stock module that is missing."
  change bootcheck codex "Follow $RIP/rip-boot-config/SKILL.md; the reference folder is $REF. Compare debian/kernel-info.mk with $REF/boot-header.txt and $REF/vendor_boot-header.txt, \
and the merged config under out/KERNEL_OBJ/.config with $REF/stock.config. Fix only differences that would stop \
this device booting; list the rest in droidian/NOTES.md."
  # Report only, on the config this build really used. Three views, most trusted first.
  report="$T/logs/config-check-$(date +%H%M%S).txt"
  box bash -c 'cfg=$1; t=$2; d=droidian; cf="python3 -I $3/scripts/tools/check-fragments.py --config $cfg"
    echo "== 1. options this build asked for that did not survive the merge"
    $cf --fragment $d/common_fragments/halium.config --fragment $d/common_fragments/droidian.config \
        --fragment $d/pacman.config --fragment $d/container.config
    echo "== 2. options Droidian asks for in its newer 6.1 fragments (not all apply to 5.15)"
    $cf --fragment $t/frag61/halium.config --fragment $t/frag61/droidian.config --fragment $t/frag61/container.config
    echo "== 3. mer-kernel-check (written for Sailfish; treat as hints)"
    perl $t/mer-kernel-check/mer_verify_kernel_config $cfg' _ "$W/images/kernel.config" "$TOOLS" "$KIT" \
    </dev/null 2>&1 | sed 's/\x1b\[[0-9;]*m//g' >"$report"
  say "kernel config check: $report"
  change kconfig codex "Read $TOOLS/aosp-kernel/SKILL.md and $report, a kernel config check of this build. \
Section 1 matters most; 2 and 3 are hints. Set what Droidian needs in droidian/pacman.config and say in \
droidian/NOTES.md why you left anything else."
  echo final >"$T/phase"
else
  say "build failed ($round of $MAX_ROUNDS rounds used): $(first_error "$blog")"
  # Agents can only edit the kernel tree, so a container or network fault is not theirs to fix.
  grep -qE 'NO_PUBKEY|is not signed|Temporary failure resolving|Cannot connect to the Docker daemon' "$blog" &&
    finish "build container problem, not a kernel problem: $blog"
  fix_failed_build "$blog"
fi
