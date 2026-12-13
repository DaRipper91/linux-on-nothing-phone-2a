#!/usr/bin/env bash
# 30-build-kernel.sh — build the Droidian kernel packages in the Droidian container.
#
# Output:
#   $PACKAGES_DIR/*.deb                          (linux-image, linux-bootimage, headers...)
#   $WORK_ROOT/images/{boot,init_boot,vendor_boot,vbmeta}.img   (copied for flashing)
#   $WORK_ROOT/images/kernel.config              (merged .config, for diffing vs stock)
#
# Default dry-run. DRY_RUN=0 to build. First build takes a long time.
source "$(dirname "$0")/lib.sh"
banner_dry_run
need "$CONTAINER_ENGINE"
[[ -f "$KERNEL_DIR/debian/kernel-info.mk" || "$DRY_RUN" != "0" ]] \
  || die "no packaging in $KERNEL_DIR — run 10-prepare-kernel.sh first"

IMAGES_DIR="$WORK_ROOT/images"
run mkdir -p "$PACKAGES_DIR" "$IMAGES_DIR"
# Never let an image from an earlier build sit beside this one.
run rm -f "$IMAGES_DIR"/{boot,init_boot,vendor_boot,vbmeta}.img "$IMAGES_DIR/kernel.config"

read -r -d '' BUILD <<'EOS' || true
set -e
apt-get update -qq
apt-get install -y -qq linux-packaging-snippets >/dev/null
cd /buildd/sources
rm -f debian/control
debian/rules debian/control
RELENG_HOST_ARCH="arm64" releng-build-package
EOS

# The published container image can lag behind Droidian's signing key, so apt rejects the
# repositories. Mount the current keys from droidian-archive-keyring (see config/keys/).
# Signature checking stays on.
KEY_MOUNTS=()
for k in droidian mobian hybris-mobian; do
  KEY_MOUNTS+=(-v "$STARTER_ROOT/config/keys/$k.gpg:/etc/apt/trusted.gpg.d/$k.gpg:ro")
done

run "$CONTAINER_ENGINE" run --rm "${KEY_MOUNTS[@]}" \
  -v "$PACKAGES_DIR:/buildd" \
  -v "$KERNEL_DIR:/buildd/sources" \
  "$BUILD_IMAGE" bash -c "$BUILD"

[[ "$DRY_RUN" == "0" ]] || { ok "dry run done"; exit 0; }

# Collect images: straight from the build tree if it survived, else from the deb.
obj="$KERNEL_DIR/out/KERNEL_OBJ"
found=0
for img in boot init_boot vendor_boot vbmeta; do
  if [[ -s "$obj/$img.img" ]]; then
    cp -v "$obj/$img.img" "$IMAGES_DIR/$img.img"; found=1
  fi
done
[[ -s "$obj/.config" ]] && cp -v "$obj/.config" "$IMAGES_DIR/kernel.config"

if (( ! found )); then
  deb=$(ls -t "$PACKAGES_DIR"/linux-bootimage-*.deb 2>/dev/null | head -1 || true)
  [[ -n "$deb" ]] || die "no images in $obj and no linux-bootimage deb in $PACKAGES_DIR"
  tmp=$(mktemp -d)
  dpkg-deb -x "$deb" "$tmp" 2>/dev/null || "$CONTAINER_ENGINE" run --rm -v "$PACKAGES_DIR:/p" -v "$tmp:/x" "$BUILD_IMAGE" dpkg-deb -x "/p/$(basename "$deb")" /x
  for img in boot init_boot vendor_boot vbmeta; do
    f=$(find "$tmp" -name "$img*.img" | head -1 || true)
    [[ -n "$f" ]] && cp -v "$f" "$IMAGES_DIR/$img.img"
  done
  rm -rf "$tmp"
fi

if [[ -s "$IMAGES_DIR/init_boot.img" && -s "$IMAGES_DIR/vendor_boot.img" ]]; then
  python3 -I "$STARTER_ROOT/scripts/tools/fit-init-boot.py" "$IMAGES_DIR" "$PART_SIZE_init_boot" "$PART_SIZE_vendor_boot"
fi

for img in boot init_boot vendor_boot vbmeta; do
  if [[ -s "$IMAGES_DIR/$img.img" ]]; then check_size "$IMAGES_DIR/$img.img" "$img"; ok "$img.img ready"
  else warn "$img.img missing or empty"; fi
done
info "Next: AGENT_BRIEF task K3 (diff kernel.config vs stock.config), then scripts/40-flash.sh kernel"
