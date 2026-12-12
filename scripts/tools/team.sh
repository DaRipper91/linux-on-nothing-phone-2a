#!/usr/bin/env bash
# team.sh — unattended kernel build with an agent team, run by droidian-team.timer.
#
#   build -> (fails) codex fixes on a branch -> claude reviews -> build again
#   build -> (works) opencode and codex do the porting tasks -> final build -> stop
#
# Stops itself after MAX_ROUNDS failed builds or one good final build.
# Every agent runs inside box(): only the kernel tree and its own settings are
# writable, and Docker, SSH keys and the desktop session are hidden. That matters:
# this user is in the docker group and has passwordless sudo.
set -uo pipefail
export PATH="$HOME/.local/bin:/usr/local/bin:/usr/bin"

W="$HOME/droidian-pacman"; K="$W/kernel/nothing/pacman"; T="$W/team"; REF="$W/stock/ref"
KIT="$HOME/pacman-droidian-starter"; MAIN=droidian; MAX_ROUNDS=4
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
  bwrap --ro-bind / / --dev /dev --proc /proc --tmpfs /tmp \
    --tmpfs "$HOME/.ssh" --tmpfs /run/user --ro-bind /dev/null /run/docker.sock \
    "${binds[@]}" --bind "$K" "$K" --unshare-pid --die-with-parent --chdir "$K" \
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
  branch="team/$name-$(date +%H%M%S)"; log="$T/logs/$name-$(date +%H%M%S).log"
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
  g commit -q -m "team($name): changes by $agent"
  verdict="$( { printf '%s\n\nReview this diff against the task: %s\nFollow %s.\nAnswer APPROVE or REJECT alone on the first line, then your reasons.\n\n' "$RULES" "$3" "$RIP/rip-patch-review/SKILL.md"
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

g checkout -q "$MAIN" || finish "cannot check out $MAIN"
phase="$(cat "$T/phase" 2>/dev/null || echo build)"
round="$(cat "$T/round" 2>/dev/null || echo 0)"
blog="$T/logs/build-$(date +%Y%m%d-%H%M%S).log"
say "build ($phase, $round failed so far): $blog"

if (cd "$KIT" && DRY_RUN=0 ./scripts/30-build-kernel.sh) >"$blog" 2>&1; then
  say "build succeeded"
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
  round=$((round + 1)); echo "$round" >"$T/round"
  say "build failed (round $round of $MAX_ROUNDS)"
  # Agents can only edit the kernel tree, so a container or network fault is not theirs to fix.
  grep -qE 'NO_PUBKEY|is not signed|Temporary failure resolving|Cannot connect to the Docker daemon' "$blog" &&
    finish "build container problem, not a kernel problem: $blog"
  ((round >= MAX_ROUNDS)) && finish "build failed $round times; last log $blog"
  change "fix$round" codex "For GKI kernel questions read $TOOLS/aosp-kernel/SKILL.md (no phone is attached). Follow $RIP/rip-kernel-build-fix/SKILL.md. The kernel build failed. The log is $blog; read its end and find the first real error. \
Fix its cause with the smallest change. Do not disable a driver or a check just to get past the error without saying so."
fi
