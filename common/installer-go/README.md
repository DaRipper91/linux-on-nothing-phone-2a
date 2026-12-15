# Go Installer (`n2a-installer` & `n2a-installer-gui`)

Pure Go **Bubble Tea TUI** and **Wails v2 Desktop GUI** for installing Linux on the Nothing Phone (2a) (`pacman` / `k6886v1_64`), sharing one tested core under `internal/`.

Shares the exact same on-disk contract as the Python reference installer in [`../installer/`](../installer/):
- Distro manifests (`*/installer.json`)
- Pinned checksums (`common/installer/stock-U2.6.sha256`, `droidian/*.sha256`)
- Phone system memory (`workshop/phone-system.json`)
- Installer SSH key (`workshop/installer_key`) and logs (`workshop/logs/`)
- Existing bash build/flash scripts (`60-build-userdata.sh`, `40-flash.sh`, `45-flash-stock.sh`, `extract-stock.sh`) and `grow-system.py`

## Build & Run — Desktop GUI (Wails v2)

Zero `npm` build step required — the Nothing OS frontend (`cmd/n2a-installer-gui/frontend/`) is embedded directly via `go:embed`. Requires GTK3 + WebKit2GTK dev packages (`webkit2gtk4.1-devel` / `gtk3-devel` on Fedora).

```sh
cd common/installer-go
go build -tags "desktop,production,webkit2_41" -o n2a-installer-gui ./cmd/n2a-installer-gui
./n2a-installer-gui
```

Or simply run `sh common/installer-go/start-gui.sh` (auto-rebuilds when sources change).

## Build & Run — Terminal TUI (Bubble Tea)

Zero CGO / zero GUI dependencies:

```sh
cd common/installer-go
go build -o n2a-installer ./cmd/n2a-installer
./n2a-installer                    # launch Bubble Tea TUI
./n2a-installer --list             # list distros without TUI
./n2a-installer --theme niflheim-dusk
./n2a-installer --theme plain --no-anim
```

## App Menu Entries (KDE / XDG)

Adds both `Phone (2a) Linux Installer (Go)` (Wails window) and `Phone (2a) Linux Installer (Go TUI)` (terminal) alongside the Python installer with a distinct Nothing Phone (2a) + Go cyan badge icon:

```sh
sh common/installer-go/add-to-menu.sh
# Remove with: sh common/installer-go/add-to-menu.sh remove
```

## TUI Controls

- `↑` / `↓` (`j` / `k`) or `1`–`9` / `0`: navigate all 10 workflow steps and update the live Hint & Tip panel
- `[` / `]`: switch distro
- `t`: cycle themes (`nothing-dark`, `niflheim-dusk`, `high-contrast`, `plain`)
- `r`: rescan connected phone
- `f`: download & SHA-256 verify missing pinned files (Droidian rootfs, devtools, boot images)
- `u`: open Guided Bootloader Unlock modal
- `l`: open in-TUI log browser (`workshop/logs/`)
- `x`: open Rescue, Backup & Bug-Report submenu (Rescue Telnet `192.168.2.15`, SSH crash-log pull, SHA-256 partition backup verification, dry-run partition backup via `05-backup-partitions.sh`, scrubbed bug-report bundle, quick boot repair)
- `?`: open Hardware & Safety Cheat Sheet modal
- `Enter`: run selected step (Step 6 lets you pick `8–32 GB` `ROOTFS_SIZE`; Build and Dry Run/Flash stream live inside the TUI with progress bars & in-TUI `YES` confirmation modal)
- `q` / `Esc`: back / cancel / quit

## Cross-Arch Release Builds

```sh
sh common/installer-go/build-release.sh
```

Builds stripped `linux/arm64` and `linux/amd64` static TUI binaries plus the native Wails GUI binary and `SHA256SUMS` into `workshop/build/go-release/`.

## Test

```sh
cd common/installer-go
go vet ./...
go test ./...
```
