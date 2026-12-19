# Checks from AGENTS.md. Run `just check` before a pull request.

check: shell tests handbook links

shell:
    #!/bin/sh
    set -e
    for f in $(git ls-files '*.sh'); do
        case "$(head -1 "$f")" in *bash*) bash -n "$f" ;; *) sh -n "$f" ;; esac
    done

tests:
    python3 furios/test_extract.py
    python3 common/test_fetch_android_rootfs.py
    python3 common/installer/test_core.py
    python3 common/installer/test_gui.py
    python3 droidian/scripts/test_wait_bootloader.py
    cd ubuntu-touch/tweaks && python3 test_aptpick.py

# Rebuild the handbook PDF only when its source changed against origin/main.
handbook:
    git diff --quiet origin/main -- droidian/docs/HANDBOOK.md || python3 droidian/docs/build_handbook_pdf.py

# Local Markdown and image links must resolve.
links:
    #!/usr/bin/env python3
    import os, re, subprocess, sys
    bad = []
    for md in subprocess.check_output(["git", "ls-files", "*.md"], text=True).splitlines():
        text = re.sub(r"```.*?```|`[^`\n]*`", "", open(md, encoding="utf-8").read(), flags=re.S)
        for target in re.findall(r"\]\(<?([^)\s>]+)", text) + re.findall(r'<img[^>]+src="([^"]+)"', text):
            path = target.split("#")[0]
            if not path or re.match(r"[a-z][a-z0-9+.-]*:", path, re.I):
                continue
            if not os.path.exists(os.path.join(os.path.dirname(md), path)):
                bad.append(f"{md}: {target}")
    print("\n".join(bad) or "links ok")
    sys.exit(bool(bad))
