########################################################################
# Droidian kernel packaging — Nothing Phone (2a), codename pacman
#
# Base: linux-packaging-snippets kernel-info.mk.example (Aug 2026).
# Values tagged [VERIFY] come from the LineageOS Pacman tree (Android 15
# era) and must be checked against YOUR stock Android 14 images with
# scripts/20-inspect-stock.sh before the first flash.
########################################################################

VARIANT = android

# Set automatically from the tree's Makefile by scripts/10-prepare-kernel.sh
# (branch mt6886/Pacman/t is 5.15.104).
KERNEL_BASE_VERSION = 5.15.104

# Stock MTK boot option + what Droidian needs. Dropped from LineageOS's
# cmdline on purpose:
#   cgroup_disable=memory  -> podman/distrobox want the memory cgroup
#   loglevel=0 / initcall_debug=0 -> we want logs while porting
# [VERIFY] against $STOCK_DIR/device/cmdline.txt. No systempart= here.
KERNEL_BOOTIMAGE_CMDLINE = bootopt=64S3,32N2,64N2 console=tty0 droidian.lvm.prefer

DEVICE_VENDOR = nothing
DEVICE_MODEL = pacman
# Pulls in droidian/mt6886.config (= Nothing's mgk_64_k515_defconfig fragment)
DEVICE_PLATFORM = mt6886
DEVICE_FULL_NAME = Nothing Phone (2a)

# Launched on Android 14 with a GKI kernel -> separate init_boot partition.
DEVICE_HAS_INIT_BOOT = 1

########################################################################
# Kernel configuration
#
# Merge order (later wins):
#   gki_defconfig
#   droidian/common_fragments/halium.config
#   droidian/common_fragments/droidian.config
#   droidian/mt6886.config        (DEVICE_PLATFORM)
#   droidian/pacman.config        (DEVICE_MODEL)
#   droidian/container.config     (EXTRA, needed for podman/distrobox + Waydroid)
########################################################################
KERNEL_CONFIG_USE_FRAGMENTS = 1
KERNEL_CONFIG_EXTRA_FRAGMENTS = container.config
KERNEL_CONFIG_USE_DIFFCONFIG = 0
KERNEL_DEFCONFIG = gki_defconfig

########################################################################
# Device tree
#
# Header v4 layout: boot = kernel only, init_boot = generic ramdisk,
# vendor_boot = DTB + vendor ramdisk (first-stage modules).
# The snippet only puts a DTB into vendor_boot when WITH_DTB = 1, so we
# keep it on even though the example says GKI devices use 0.
# Board overlays stay in the STOCK dtbo partition: we do not build or
# flash dtbo.
########################################################################
KERNEL_IMAGE_WITH_DTB = 1
# [VERIFY] build output name; compare its decompiled form with
# $STOCK_DIR/unpacked/vendor_boot/dtb.dts
KERNEL_IMAGE_DTB = arch/arm64/boot/dts/mediatek/mt6886.dtb
KERNEL_IMAGE_WITH_DTB_OVERLAY = 0
KERNEL_IMAGE_WITH_DTB_OVERLAY_IN_KERNEL = 0

########################################################################
# mkbootimg values  [VERIFY] all of these with 20-inspect-stock.sh
# (LineageOS Aerodactyl BoardConfig-common.mk values shown)
# Header v4 ignores the offsets for boot.img; vendor_boot uses them.
########################################################################
KERNEL_BOOTIMAGE_PAGE_SIZE = 4096
KERNEL_BOOTIMAGE_BASE_OFFSET = 0x3fff8000
KERNEL_BOOTIMAGE_KERNEL_OFFSET = 0x00008000
KERNEL_BOOTIMAGE_INITRAMFS_OFFSET = 0x26f08000
KERNEL_BOOTIMAGE_SECONDIMAGE_OFFSET = 0x00000000
KERNEL_BOOTIMAGE_TAGS_OFFSET = 0x07c88000
KERNEL_BOOTIMAGE_DTB_OFFSET = 0x07c88000

# Fill from the stock boot header if the bootloader rejects a mismatch.
# KERNEL_BOOTIMAGE_PATCH_LEVEL = 2024-xx-xx
# KERNEL_BOOTIMAGE_OS_VERSION = 14.0.0

KERNEL_BOOTIMAGE_VERSION = 4
KERNEL_INITRAMFS_COMPRESSION = lz4

# Our kernel cannot load stock vendor modules (different config ->
# different symbol CRCs), so vendor_boot must carry modules built from
# THIS tree. List them in droidian/modules.load (see 20-inspect-stock.sh).
KERNEL_BOOTIMAGE_GENERATE_VENDOR_BOOT = 1
KERNEL_BOOTIMAGE_VENDOR_CMDLINE =

########################################################################
# Android verified boot
########################################################################
DEVICE_VBMETA_REQUIRED = 1
DEVICE_VBMETA_IS_SAMSUNG = 0
# 64 MiB boot partition (LineageOS BoardConfig). Leave empty first;
# set it only if the bootloader wants an AVB footer.
KERNEL_BOOTIMAGE_PARTITION_SIZE =

########################################################################
# Automatic flashing on package upgrades — OFF until the port boots.
# Turn on once boot/vendor_boot/init_boot flashing from the device is
# proven (flash-bootimage must handle all three partitions).
########################################################################
FLASH_ENABLED = 0
FLASH_IS_AONLY = 0
FLASH_IS_LEGACY_DEVICE = 0
FLASH_IS_EXYNOS = 0
FLASH_USE_TELNET = 0
# [VERIFY] with: adb shell getprop ro.product.vendor.manufacturer / .model
FLASH_INFO_MANUFACTURER = Nothing
FLASH_INFO_MODEL = A142
FLASH_INFO_CPU = MT6886
FLASH_INFO_DEVICE_IDS = Pacman

########################################################################
# Build settings — android13-5.15 GKI tree, clang r450784e upstream.
# Droidian packages r450784d (its Android 13 toolchain); same major.
########################################################################
BUILD_CROSS = 1
BUILD_TRIPLET = aarch64-linux-gnu-
BUILD_CLANG_TRIPLET = aarch64-linux-gnu-
BUILD_CC = clang
BUILD_LLVM = 1
BUILD_SKIP_MODULES = 0

CLANG_VERSION = 14.0-r450784d
CLANG_CUSTOM = 0
BUILD_PATH = /usr/lib/llvm-android-$(CLANG_VERSION)/bin

DEB_TOOLCHAIN = linux-initramfs-halium-generic:arm64, binutils-aarch64-linux-gnu, clang-android-14.0-r450784d, gcc-aarch64-linux-gnu, lz4, libelf-dev, dwarves

DEB_BUILD_ON = amd64
DEB_BUILD_FOR = arm64
KERNEL_ARCH = arm64

# Stock uses Image.lz4. Fall back to Image.gz if the bootloader refuses it.
KERNEL_BUILD_TARGET = Image.lz4
