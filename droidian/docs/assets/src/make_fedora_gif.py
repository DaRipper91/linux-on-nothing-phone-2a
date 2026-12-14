#!/usr/bin/env python3
"""Generate the patch-evidence animation and static SVG companion.

The historical filename is retained for README compatibility. Fedora distrobox
is explicitly untested; the animation reports actual patches and pending checks.
"""

from make_evidence_gifs import write_animation

if __name__ == "__main__":
    write_animation("fedora-stack")
