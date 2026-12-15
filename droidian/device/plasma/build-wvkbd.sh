#!/usr/bin/env bash
set -e
sed -i 's/^Types: deb$/Types: deb deb-src/' /etc/apt/sources.list.d/debian.sources
apt-get -qq update >/dev/null
apt-get -qq install -y --no-install-recommends dpkg-dev gcc make pkg-config libc6-dev libwayland-dev libwayland-bin wayland-protocols libpango1.0-dev libxkbcommon-dev scdoc python3 >/dev/null
mkdir /tmp/s && cd /tmp/s && apt-get -qq source wvkbd=0.15-1 >/dev/null && cd wvkbd-*/
python3 -I - <<'PY'
import re
s = open("main.c").read()
m = re.search(r"\nlayer_surface_configure\(void \*data, struct zwlr_layer_surface_v1 \*(\w+),\s*uint32_t (\w+),\s*uint32_t (\w+),\s*uint32_t (\w+)\)\n\{\n", s)
surf, serial, w, h = m.groups()
fix = f"""    /* Wayfire first configures 0x0 and sends the real size right after */
    if (!{w} || !{h}) {{
        zwlr_layer_surface_v1_ack_configure({surf}, {serial});
        return;
    }}
"""
s = s[:m.end()] + fix + s[m.end():]
open("main.c", "w").write(s)
PY
diff -u <(tar -xOf ../wvkbd_*.orig.tar.* --wildcards '*/main.c') main.c > /out/wvkbd-wayfire-zero-size.patch || true
make -s 2>&1 | grep -E "error" || true
cp wvkbd-mobintl /out/ && strip /out/wvkbd-mobintl
