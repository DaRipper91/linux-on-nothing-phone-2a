#!/usr/bin/env bash
# 10-prepare-kernel.sh — clone Nothing's 2a kernel and lay Droidian packaging on top.
#
# Result: $KERNEL_DIR on branch $WORK_BRANCH with
#   debian/            (kernel-info.mk, rules, source/format)
#   droidian/          (pacman.config, mt6886.config, container.config, modules.load,
#                       common_fragments/halium.config + droidian.config)
# and $MODULES_DIR holding Nothing's out-of-tree modules (wifi/bt/gps, Mali GPU).
#
# Default dry-run. DRY_RUN=0 to act. Re-runnable: skips clones that exist.
source "$(dirname "$0")/lib.sh"
banner_dry_run
need git

run mkdir -p "$(dirname "$KERNEL_DIR")" "$PACKAGES_DIR"

# Copy only if the kernel tree has no such file, so a re-run keeps the edits made
# in PRs (K1-K4). FORCE_COPY=1 overwrites with the bundle's version.
install_once() {
  if [[ -e "$2" && "${FORCE_COPY:-0}" != "1" ]]; then
    info "keeping existing $2"
  else
    run cp -v "$1" "$2"
  fi
}

# 1. Kernel source -----------------------------------------------------------
if [[ -d "$KERNEL_DIR/.git" ]]; then
  ok "kernel already cloned at $KERNEL_DIR"
else
  info "cloning kernel ($KERNEL_BRANCH) — large download"
  run git clone --depth 1 --single-branch -b "$KERNEL_BRANCH" "$KERNEL_UPSTREAM" "$KERNEL_DIR"
fi

if [[ "$DRY_RUN" == "0" ]]; then
  cd "$KERNEL_DIR" || die "cannot cd to $KERNEL_DIR"
  if git show-ref --quiet "refs/heads/$WORK_BRANCH"; then
    run git checkout "$WORK_BRANCH"
  else
    run git checkout -b "$WORK_BRANCH"
  fi
fi

# 2. Packaging + device fragments from this bundle ---------------------------
run mkdir -p "$KERNEL_DIR/debian/source" "$KERNEL_DIR/droidian/common_fragments"
install_once "$STARTER_ROOT/kernel/debian/kernel-info.mk" "$KERNEL_DIR/debian/kernel-info.mk"
install_once "$STARTER_ROOT/kernel/debian/rules"          "$KERNEL_DIR/debian/rules"
install_once "$STARTER_ROOT/kernel/debian/source/format"  "$KERNEL_DIR/debian/source/format"
run chmod +x "$KERNEL_DIR/debian/rules"
install_once "$STARTER_ROOT/kernel/droidian/pacman.config"  "$KERNEL_DIR/droidian/pacman.config"
install_once "$STARTER_ROOT/kernel/droidian/modules.load"   "$KERNEL_DIR/droidian/modules.load"

# 3. MediaTek platform fragment = Nothing's own MTK defconfig fragment --------
# Nothing builds gki_defconfig + mgk_64_k515_defconfig. We mirror that:
# KERNEL_DEFCONFIG=gki_defconfig, DEVICE_PLATFORM=mt6886 -> droidian/mt6886.config.
install_once "$KERNEL_DIR/arch/arm64/configs/mgk_64_k515_defconfig" "$KERNEL_DIR/droidian/mt6886.config"

# 4. Droidian common fragments (5.10 GKI set as the 5.15 starting point) ------
frag_tmp="$WORK_ROOT/.common_fragments"
if [[ -d "$frag_tmp/.git" ]]; then
  ok "common fragments already fetched"
else
  run git clone --depth 1 -b "$FRAGMENTS_BRANCH" "$FRAGMENTS_UPSTREAM" "$frag_tmp"
fi
install_once "$frag_tmp/halium.config"    "$KERNEL_DIR/droidian/common_fragments/halium.config"
install_once "$frag_tmp/droidian.config"  "$KERNEL_DIR/droidian/common_fragments/droidian.config"
install_once "$frag_tmp/container.config" "$KERNEL_DIR/droidian/container.config"
# Autogroup off, as on the stock 2a kernel. With it on, MediaTek's aee_hangdet
# module fails to link (autogroup_path is not exported) and signal_struct no
# longer matches what stock vendor modules were built against.
run sed -i 's/^CONFIG_SCHED_AUTOGROUP=y$/# CONFIG_SCHED_AUTOGROUP is not set/' "$KERNEL_DIR/droidian/container.config"

# Nothing's tree does not list the 2a's device tree, so vendor_boot gets none.
# -@ keeps the symbols the stock dtbo needs to overlay onto it.
dtmk="$KERNEL_DIR/arch/arm64/boot/dts/mediatek/Makefile"
if ! grep -q 'mt6886\.dtb' "$dtmk" 2>/dev/null; then
  run bash -c 'printf "%s\n" "dtb-\$(CONFIG_ARCH_MEDIATEK) += mt6886.dtb" "DTC_FLAGS_mt6886 += -@" >>"$1"' _ "$dtmk"
fi

# 5. Pin KERNEL_BASE_VERSION to the tree's Makefile ---------------------------
if [[ "$DRY_RUN" == "0" ]]; then
  v=$(awk -F' = ' '/^VERSION =/{a=$2} /^PATCHLEVEL =/{b=$2} /^SUBLEVEL =/{c=$2} END{print a"."b"."c}' "$KERNEL_DIR/Makefile")
  sed -i "s/^KERNEL_BASE_VERSION = .*/KERNEL_BASE_VERSION = $v/" "$KERNEL_DIR/debian/kernel-info.mk"
  ok "KERNEL_BASE_VERSION set to $v"
else
  printf '[dry ] would set KERNEL_BASE_VERSION from %s/Makefile\n' "$KERNEL_DIR"
fi

# 6. Out-of-tree vendor modules (needed in phase 3) ---------------------------
if [[ -d "$MODULES_DIR/.git" ]]; then
  ok "vendor modules already cloned"
else
  run git clone --depth 1 --single-branch -b "$MODULES_BRANCH" "$MODULES_UPSTREAM" "$MODULES_DIR"
fi

# 7. Commit + remote -----------------------------------------------------------
if [[ "$DRY_RUN" == "0" ]]; then
  cd "$KERNEL_DIR" || die "cannot cd to $KERNEL_DIR"
  # The kernel's .gitignore ignores /debian/, so force it.
  git add -f debian droidian
  git commit -m "droidian: initial packaging for Nothing Phone (2a) (pacman)" || info "nothing new to commit"
  if [[ "$KERNEL_FORK" != *"<PLACEHOLDER"* ]] && ! git remote | grep -qx fork; then
    git remote add fork "$KERNEL_FORK"
    info "remote 'fork' added. Push with: git push -u fork $WORK_BRANCH (then open a PR/MR)"
  fi
fi

ok "kernel tree prepared. Next: scripts/20-inspect-stock.sh"
