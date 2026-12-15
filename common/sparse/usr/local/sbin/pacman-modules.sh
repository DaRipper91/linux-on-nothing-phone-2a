#!/bin/sh
# Load the Nothing Phone (2a) second-stage modules. Sound is skipped: loading it panicked the kernel.
LIST=/etc/pacman-modules.list
FLAG=/var/lib/pacman-modules.loading
grep -vE 'snd|audio|-afe|^adsp-v[12]$|^mt6886-mt6368$|^mtk-soc|^mtk-sp-|^mali_|mtk_gpufreq_mt6835' "$LIST" |
while read -r m; do modprobe -q "$m" || echo "skipped: $m"; done
# Crash guard: if the last attempt at graphics never finished, leave it off so the phone still boots.
if [ -e "$FLAG" ]; then echo "graphics driver crashed last boot; not loading (remove $FLAG to retry)"; exit 0; fi
touch "$FLAG"; sync
for m in mali_mgm_mt6886 mali_prot_alloc_mt6886 mali_kbase_mt6886; do modprobe "$m" || echo "FAILED: $m"; done
sleep 3; rm -f "$FLAG"; sync
