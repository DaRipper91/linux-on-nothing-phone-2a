# Debug log template

Use this when a boot/gate fails. No guesses — only observed facts.

## Context

- Date/time:
- Gate: (G1/G2/G3)
- Action taken (exact command):
- Slot state (A/B active, recovery slot intact?):
- Build/image used:
- Stock base: Nothing OS 2.6 / vendor API 33? (confirm)

## Host observations

```text
# dmesg -w excerpt

# ip -br link

# fastboot/adb output
```

## Device observations

```text
# telnet/ssh output

# dmesg tail

# logcat excerpt (if available)
```

## What changed since last known good

- 

## Hypothesis (label as hypothesis)

- 

## Next smallest test

- 
