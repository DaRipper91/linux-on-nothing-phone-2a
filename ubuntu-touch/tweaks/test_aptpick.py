import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import aptpick as a
sample = """Listing... Done
ripgrep/noble 14.1.1-1 arm64 [upgradable from: 14.1.0-1]
lomiri/noble 2:1 arm64 [upgradable from: 1:9]
git/noble-updates 1:2.43.0-2 arm64 [upgradable from: 1:2.43.0-1]
libc6/noble 2.40 arm64 [upgradable from: 2.39]
"""
p = a.parse_upgradable(sample)
assert [x[0] for x in p] == ["ripgrep", "lomiri", "git", "libc6"]
assert p[0] == ("ripgrep", "14.1.0-1", "14.1.1-1")
assert a.parse_choice("a", p) == ["ripgrep", "git"]
assert a.parse_choice("all", p) == ["ripgrep", "lomiri", "git", "libc6"]
assert a.parse_choice("3 1-2, 1", p) == ["git", "ripgrep", "lomiri"]
for bad in ("0", "5", "3-1", "x"):
    try: a.parse_choice(bad, p); raise AssertionError(bad)
    except ValueError: pass
print("parsing and selection tests passed")
