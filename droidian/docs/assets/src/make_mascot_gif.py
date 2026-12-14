#!/usr/bin/env python3
"""Generate the five-distro evidence animation and static SVG companion.

The historical filename is retained for README compatibility. This summarizes
observed device sessions; it does not simulate a successful flash or live boot.
"""

from make_evidence_gifs import write_animation

if __name__ == "__main__":
    write_animation("mascot-transform")
