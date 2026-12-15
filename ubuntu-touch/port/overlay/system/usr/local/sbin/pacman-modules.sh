#!/bin/sh
# Load the Nothing Phone (2a) second-stage modules. Sound is skipped: loading it panicked the kernel.
FLAG=/var/lib/pacman-modules.loading
for d in /android/vendor_dlkm /vendor_dlkm; do [ -f $d/lib/modules/modules.load ] && LIST=$d/lib/modules/modules.load && break; done
if [ -n "$LIST" ]; then
    sed 's/\.ko$//' "$LIST" |
    grep -vE 'snd|audio|-afe|^adsp-v[12]$|^mt6886-mt6368$|^mtk-soc|^mtk-sp-|^mali_|mtk_gpufreq_mt6835' |
    while read -r m; do modprobe -q "$m" || echo "skipped: $m"; done
else
    echo "vendor_dlkm module list not found"
fi
# Crash guard: if the last attempt at graphics never finished, leave it off so the phone still boots.
if [ -e "$FLAG" ]; then echo "graphics driver crashed last boot; not loading (remove $FLAG to retry)"; exit 0; fi
touch "$FLAG"; sync
for m in mali_mgm_mt6886 mali_prot_alloc_mt6886 mali_kbase_mt6886; do modprobe "$m" || echo "FAILED: $m"; done
sleep 3; rm -f "$FLAG"; sync
