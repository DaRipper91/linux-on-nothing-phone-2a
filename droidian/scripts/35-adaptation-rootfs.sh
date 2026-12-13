#!/usr/bin/env bash
# 35-adaptation-rootfs.sh — adaptation package + flashable Droidian rootfs image.
#
# Wraps Droidian's documented flow (droidian-build-tools + rootfs-builder) with
# three fixes for this setup:
#   * droidian-build-tools defaults to bookworm; we force trixie.
#   * indexing the local apt repo runs inside the build container, so the
#     CachyOS host needs no dpkg-dev / apt-utils.
#   * the adaptation builds on the amd64 image, cross-targeting arm64 (no qemu).
#
# Subcommands, in order:
#   init        create the device template (nothing/pacman, API 33, phone)
#   package     build adaptation-nothing-pacman(-configs) into the local apt repo
#   add-kernel  copy kernel .debs from $PACKAGES_DIR into the repo + list them
#   index       rebuild Packages/Release and sign (run after package/add-kernel)
#   rootfs      build the LVM userdata image with debos (privileged container)
#
# Default dry-run. DRY_RUN=0 to act.
source "$(dirname "$0")/lib.sh"
banner_dry_run
need git gpg "$CONTAINER_ENGINE"

export DROIDIAN_RELEASE="trixie"
ADAPT_ROOT="$WORK_ROOT/adaptation"
DEVICE_PATH="$ADAPT_ROOT/$DEVICE_VENDOR/$DEVICE_CODENAME"
SLUG="$DEVICE_VENDOR-$DEVICE_CODENAME"
PKG_DIR="$DEVICE_PATH/packages/adaptation-$SLUG"
REPO_DIR="$DEVICE_PATH/droidian/apt"
YML="$DEVICE_PATH/droidian/community_devices.yml"

cmd="${1:-}"
case "$cmd" in
  init)
    need git-lfs
    if [[ -d "$BUILD_TOOLS_DIR/.git" ]]; then ok "build tools present"
    else run git clone https://github.com/droidian-releng/droidian-build-tools "$BUILD_TOOLS_DIR"; fi
    [[ ! -e "$DEVICE_PATH" ]] || die "$DEVICE_PATH exists — delete it to re-init"
    run mkdir -p "$ADAPT_ROOT"
    if [[ "$DRY_RUN" == "0" ]]; then
      ( cd "$BUILD_TOOLS_DIR/bin" && \
        ./droidian-new-device -v "$DEVICE_VENDOR" -n "$DEVICE_CODENAME" -c arm64 \
          -a "$DROIDIAN_API" -r "$DEVICE_VARIANT" -d "$ADAPT_ROOT" )
    else
      printf '[dry ] droidian-new-device -v %s -n %s -c arm64 -a %s -r %s -d %s\n' \
        "$DEVICE_VENDOR" "$DEVICE_CODENAME" "$DROIDIAN_API" "$DEVICE_VARIANT" "$ADAPT_ROOT"
    fi
    info "Device files go under $PKG_DIR/sparse/ (Linux paths). See AGENT_BRIEF task A1."
    info "Keep $DEVICE_PATH/private/ out of any public repo — it holds the signing key."
    ;;

  package)
    [[ -d "$PKG_DIR/debian" || "$DRY_RUN" != "0" ]] || die "run '$0 init' first"
    result="$WORK_ROOT/.adapt-result"
    run rm -rf "$result"; run mkdir -p "$result"
    run "$CONTAINER_ENGINE" run --rm \
      -v "$result:/buildd" -v "$PKG_DIR:/buildd/sources" -v "$REPO_DIR:/buildd/local-repo" \
      -e RELENG_FULL_BUILD=yes -e RELENG_HOST_ARCH=arm64 \
      "quay.io/droidian/build-essential:${DROIDIAN_RELEASE}-amd64" \
      /bin/sh -c 'cd /buildd/sources && releng-build-package'
    run find "$result" -maxdepth 1 -name '*.deb' -exec mv -v {} "$REPO_DIR" \;
    info "now run: $0 index"
    ;;

  add-kernel)
    shopt -s nullglob
    debs=("$PACKAGES_DIR"/linux-*.deb)
    ((${#debs[@]})) || die "no linux-*.deb in $PACKAGES_DIR — run 30-build-kernel.sh"
    for d in "${debs[@]}"; do run cp -v "$d" "$REPO_DIR/"; done
    # Add each kernel package name to the image's package list (once).
    for d in "${debs[@]}"; do
      name="$(basename "$d")"; name="${name%%_*}"
      [[ "$name" == *-dbg* || "$name" == linux-headers-* ]] && continue
      if [[ "$DRY_RUN" == "0" ]]; then
        grep -q -- "- $name\$" "$YML" || sed -i "/^  packages:/a\\    - $name" "$YML"
      else
        printf '[dry ] would list %s in %s\n' "$name" "$YML"
      fi
    done
    info "now run: $0 index"
    ;;

  index)
    run "$CONTAINER_ENGINE" run --rm -v "$REPO_DIR:/repo" "$BUILD_IMAGE" \
      /bin/sh -c 'apt-get update -qq && apt-get install -y -qq dpkg-dev apt-utils >/dev/null && cd /repo && dpkg-scanpackages . /dev/null > Packages && apt-ftparchive release . > Release'
    run gpg --homedir "$DEVICE_PATH/private/gpg" -a --yes --clearsign --output "$REPO_DIR/InRelease" --detach-sign "$REPO_DIR/Release"
    if [[ "$DRY_RUN" == "0" ]]; then
      ( cd "$REPO_DIR" && git add . && git commit -qm "[apt] reindex $(date -Iseconds)" || true )
    fi
    ok "local apt repo indexed"
    ;;

  rootfs)
    [[ -f "$YML" || "$DRY_RUN" != "0" ]] || die "run '$0 init' first"
    run mkdir -p "$DEVICE_PATH/droidian/images"
    run "$CONTAINER_ENGINE" run --privileged \
      -v "$DEVICE_PATH/droidian/images:/buildd/out" \
      -v /dev:/host-dev -v /sys/fs/cgroup:/sys/fs/cgroup \
      -v "$DEVICE_PATH/droidian:/buildd/sources" \
      --security-opt seccomp:unconfined --cgroupns host \
      "$ROOTFS_IMAGE" /bin/sh -c \
      "cd /buildd/sources; DROIDIAN_VERSION=next ./generate_device_recipe.py ${DEVICE_VENDOR}_${DEVICE_CODENAME} arm64 phosh $DEVICE_VARIANT $DROIDIAN_API && debos --disable-fakemachine generated/droidian.yaml"
    info "image(s) in $DEVICE_PATH/droidian/images — flash with: scripts/40-flash.sh rootfs <image>"
    ;;

  *) die "usage: $0 init | package | add-kernel | index | rootfs" ;;
esac
