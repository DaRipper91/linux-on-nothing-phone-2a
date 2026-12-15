# Go Installer (`n2a-installer`)

Pure Go Bubble Tea TUI for installing Linux on the Nothing Phone (2a) (`pacman` / `k6886v1_64`).

Shares the exact same on-disk contract as the Python reference installer in [`../installer/`](../installer/):
- Distro manifests (`*/installer.json`)
- Pinned checksums (`common/installer/stock-U2.6.sha256`, `droidian/*.sha256`)
- Phone system memory (`workshop/phone-system.json`)
- Installer SSH key (`workshop/installer_key`) and logs (`workshop/logs/`)
- Existing bash build and flash scripts (`60-build-userdata.sh`, `40-flash.sh`, `45-flash-stock.sh`, `extract-stock.sh`)

## Build & Run

```sh
cd common/installer-go
go build -o n2a-installer ./cmd/n2a-installer
./n2a-installer                    # launch Bubble Tea TUI
./n2a-installer --list             # list distros without TUI
./n2a-installer --theme niflheim-dusk
./n2a-installer --theme plain --no-anim
```

## Controls

- `↑` / `↓` (`j` / `k`) or `1`–`9`: navigate workflow steps and update the live Hint & Tip panel
- `[` / `]`: switch distro
- `t`: cycle themes (`nothing-dark`, `niflheim-dusk`, `high-contrast`, `plain`)
- `r`: rescan connected phone
- `l`: open in-TUI log browser (`workshop/logs/`)
- `?`: open Hardware & Safety Cheat Sheet modal
- `Enter`: run selected step
- `q` / `Esc`: back / quit

## Test

```sh
cd common/installer-go
go test ./...
go vet ./...
```
