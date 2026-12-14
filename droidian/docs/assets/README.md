# Repository visuals

These visuals summarize the documented Nothing Phone (2a) bring-up as of **2026-12-14**.
They are diagrams of recorded results, not live device telemetry or proof that a fresh
build works. The Droidian, Sailfish OS and Ubuntu Touch gallery images are original
device captures; the FuriOS gallery image (`4-furios-terminal-clean.png`) is a retouched
terminal preview with terminal error text cleared for presentation (the unedited original
capture is retained separately); the Arch image is a photograph of a direct-panel color
test, not a working desktop.

## Evidence sources

- [Droidian device notes](../DEVICE_NOTES.md), [Plasma patches](../../device/plasma/README.md),
  and [device overlay](../../../common/sparse/) record the module, display, input and radio fixes.
- [Ubuntu Touch](../../../ubuntu-touch/README.md), [Sailfish OS](../../../sailfish/README.md),
  [FuriOS](../../../furios/README.md), and [Arch Linux ARM](../../../arch/README.md)
  distinguish observed sessions from untested builds and unsupported hardware.
- [Release posts](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases)
  identify what is downloadable: Droidian modules, an older Ubuntu Touch rootfs and
  historical boot artifacts, and scripts for the other distributions.
- Fedora distrobox remains **untested**. No graphic claims a verified Fedora launch,
  app export, or accelerated container desktop.

## Animation and static companions

Historical filenames are retained so existing README links continue to work:

| Animation | Content | Static version |
|---|---|---|
| `mascot-transform.gif` | Five-distro boot results and limitations | [SVG](mascot-transform.svg) |
| `fedora-stack.gif` | Applied patches, pending rebuild checks, and Fedora's untested status | [SVG](fedora-stack.svg) |
| `demo-dry-run.gif` | Published release artifact inventory; illustrated summary, not terminal output | [SVG](demo-dry-run.svg) |

Every animation keeps all facts visible and changes only the highlighted row every
1.8 seconds. GIFs cannot honor browser reduced-motion preferences; use the static SVGs
when motion is unwanted. Decorative CSS animations in the other SVGs include
`prefers-reduced-motion` handling. Distributable SVGs use concrete dark palette colors
and explicit font properties so static rasterizers can render their labels as well.

## Regenerate

From the **repository root**:

```sh
bash droidian/docs/assets/src/build.sh
```

The build needs Python 3, **CairoSVG**, **Pillow**, a usable DejaVu Sans / DejaVu Sans Mono
font installation, and one SVG renderer for the social preview PNG: `resvg`,
`rsvg-convert`, or ImageMagick's `magick`. CairoSVG also needs its native Cairo runtime.
The build checks the Python imports before changing generated outputs. Font versions
and renderer versions can affect exact pixels; the SVG source and text are authoritative.

The build normalizes SVG presentation for static renderers, synchronizes SVG sources
and distributables, regenerates section headers and the social preview PNG, and creates
the three evidence animations plus their static SVG companions. It does not contact
or modify a phone. Update the snapshot text in [make_evidence_gifs.py](src/make_evidence_gifs.py)
and the corresponding docs when new evidence changes a claim.

An optional VHS tape is separate: from the `droidian/` directory,
`vhs docs/assets/src/demo-dry-run.tape` records the host preflight and guarded usage
commands to `preflight-recording.gif`. This is not part of the normal evidence build;
its output depends on the host and any connected device. `RECORD_VHS=1` explicitly
requests that recording during the build when VHS is installed.
