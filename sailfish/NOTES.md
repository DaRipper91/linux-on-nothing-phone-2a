# Sailfish OS on the Nothing Phone (2a): research, 2026-12-13

Written before the bring-up; see [README.md](README.md) for what was done. I found no existing
port for this phone or its MT6886 chip.

## Best route found

A community port runs on FuriLabs phones: <https://github.com/sailfish-on-furiphone>.
It uses a Halium base on MediaTek, as our Droidian and Ubuntu Touch ports do.

| Device | Latest release seen | Download |
|---|---|---|
| krypton (FLX1) | 5.1.0.11 testing-8, 2026-11-01 | 747 MB |
| radon | 5.2.0.22 devel-alpha5, 2026-11-24 (file name says krypton) | 863 MB |

The release is a plain root-filesystem tarball. Their install steps untar it onto an ext4
volume, so we can untar it into an image file on `/userdata` instead. Do **not** follow
their steps as written: they use FuriLabs' partition tool and `mkfs`.

## What we would need to do

1. Kernel: **checked 2026-12-13** against `mer_verify_kernel_config` (5.15.104-nothing-pacman):
   168 options, 18 required ones wrong, 49 optional ones wrong. The basics (devtmpfs, cgroups,
   namespaces, SysV IPC, `/proc/config.gz`) pass. Wrong required options:
   - Fix before expecting a normal login: `TMPFS_POSIX_ACL` off.
   - Networking and VPN: `INET_AH`, `INET6_AH`, `INET_IPCOMP`, `IP_NF_MATCH_RPFILTER`,
     `L2TP_IP`, `L2TP_V3`, `NET_L3_MASTER_DEV`, `NF_LOG_IPV4/6`, `PPPOE`, `PPP_ASYNC`,
     `PPP_SYNC_TTY`, `PPP_FILTER`, `PPP_MULTILINK`.
   - Other: `QUOTA_NETLINK_INTERFACE` off, `DUMMY` on, `STATIC_USERMODEHELPER` on.
   Re-run: `python3 -I check_kernel.py <checker> <config> 5.15.104`.
2. Build `sailfish.img` from the release tarball on the phone.
3. Disarm anything that writes partitions, before the first boot. Their config has a
   `flash-bootimage.conf` and a `-flashing` package.
4. Replace the FLX1 device settings with ours (display size, cutout, udev, audio, Wi-Fi,
   telephony). Our `android-rootfs.img` and boot images stay.
5. Make the initramfs boot it, one time only, as with Arch.
6. Test in order: USB shell, screen, touch, Wi-Fi, audio, telephony.

## Open risks

- **Android version.** Our vendor is Android 13 (API 33). The FLX1 configuration appears to
  target an older base (FuriOS ships `adaptation-hybris-api32` for it). Not confirmed for
  the Sailfish build.
- **libhybris on Android 13.** A `hybris-20.0` branch exists; public notes call it work in
  progress (2024 sources, may be stale).
- **Radon release naming.** The radon release asset is named krypton. Check its contents.
- **Licence.** Community ports run without Jolla's paid parts (no Android app support).
  From general knowledge, not checked today.

## If the FLX1 route fails

A port built from source with Jolla's HADK (<https://hadk.sailfishos.org>) against a
`hybris-20.0` Android tree: a much larger job.

## Video recording findings (2026-12-14)

- The hardware encoder `c2.mtk.avc.encoder` returns a zero-length SPS/PPS header at 720p,
  1080p and 4K (`mtk_venc_encode_header failed`). A mismatch between the phone's newer
  `vcp` firmware and the Android 14 driver is a suspicion, not a finding.
- Setting `debug.stagefright.swcodec true` selects the software encoder; 720p and 1080p
  then record and play back. 4K still fails.
- The raw recorder path in `gst-droid` is also broken: it never registers callbacks on the
  recording buffer queue, so frames are rejected and stopping hangs.

## Audio modules

One Sailfish start reset about 18 seconds in, while the MediaTek audio modules
(`snd_soc_mt6886_afe` among them) were loading. A later start succeeded. Treat audio
module loading as unsafe on every distro until the cause is found.
