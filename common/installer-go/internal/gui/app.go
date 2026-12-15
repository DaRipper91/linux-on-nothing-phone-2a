// Package gui exposes the Go installer backend as Wails-bound methods and events
// for the Nothing Phone (2a) native desktop GUI, sharing 100% of internal/* packages.
package gui

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/backup"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/fetch"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/firstboot"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/flash"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/phone"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/rescue"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/scan"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/setup"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/stream"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/tui"
)

// EmitFunc delivers asynchronous backend events to the frontend (or test collector).
type EmitFunc func(event string, data any)

// DistroView is the JSON payload for one distro in the sidebar.
type DistroView struct {
	Order      int                `json:"order"`
	Folder     string             `json:"folder"`
	Name       string             `json:"name"`
	Status     string             `json:"status"`
	About      string             `json:"about"`
	Built      int                `json:"built"`
	Total      int                `json:"total"`
	Ready      bool               `json:"ready"`
	HasBuild   bool               `json:"hasBuild"`
	HasImage   bool               `json:"hasImage"`
	ImageBuilt  bool              `json:"imageBuilt"`
	NextStepNum int               `json:"nextStepNum"`
	NextStepMsg string            `json:"nextStepMsg"`
	Plan        []core.PlanStep   `json:"plan"`
	Modes      []InstallModeView  `json:"modes"`
}

// InstallModeView enriches core.InstallMode with live fit evaluation.
type InstallModeView struct {
	Index       int    `json:"index"`
	Name        string `json:"name"`
	About       string `json:"about"`
	NeedsSlot   bool   `json:"needsSlot"`
	Fit         string `json:"fit"`
	Leaves      string `json:"leaves"`
}

// ActionView describes one workflow action with live availability and tailored tip.
type ActionView struct {
	Num       int    `json:"num"`
	Hotkey    string `json:"hotkey"`
	Key       string `json:"key"`
	Name      string `json:"name"`
	Badge     string `json:"badge"`
	Available bool   `json:"available"`
	What      string `json:"what"`
	Safety    string `json:"safety"`
	Tip       string `json:"tip"`
}

// SystemChoice represents one selectable OS in scan override / unknown-system prompts.
type SystemChoice struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// PhoneView summarizes the latest scan.Result for the frontend.
type PhoneView struct {
	Mode        string   `json:"mode"`
	ModeText    string   `json:"modeText"`
	System      string   `json:"system"`
	SystemLabel string   `json:"systemLabel"`
	Detail      string   `json:"detail"`
	Guess       []string `json:"guess"`
	Seen        string   `json:"seen"`
	Description string   `json:"description"`
}

// StateSnapshot is returned to hydrate or refresh the entire GUI cleanly.
type StateSnapshot struct {
	Repo          string         `json:"repo"`
	WorkRoot      string         `json:"workRoot"`
	DiskFreeGB    float64        `json:"diskFreeGB"`
	MinBuildGB    float64        `json:"minBuildGB"`
	PasswordState string         `json:"passwordState"`
	PasswordSet   bool           `json:"passwordSet"`
	SSHOn         bool           `json:"sshOn"`
	Busy          bool           `json:"busy"`
	ActiveTask    string         `json:"activeTask"`
	Phone         PhoneView      `json:"phone"`
	Distros       []DistroView   `json:"distros"`
	Systems       []SystemChoice `json:"systems"`
	DiscoveredKey []string       `json:"discoveredKeys"`
}

// LogEntry describes a saved log file in workshop/logs/.
type LogEntry struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	Modified string `json:"modified"`
}

// TaskEvent is emitted on "task:update" to drive progress bars, terminal lines, and prompts.
type TaskEvent struct {
	Kind       string  `json:"kind"` // "start", "log", "progress", "prompt", "rescue", "done"
	Task       string  `json:"task,omitempty"`
	Label      string  `json:"label,omitempty"`
	Line       string  `json:"line,omitempty"`
	Percent    float64 `json:"percent,omitempty"`
	HasPercent bool    `json:"hasPercent,omitempty"`
	Prompt     string  `json:"prompt,omitempty"`
	Password   bool    `json:"password,omitempty"`
	OK         bool    `json:"ok,omitempty"`
	AskReboot  bool    `json:"askReboot,omitempty"`
	LogPath    string  `json:"logPath,omitempty"`
}

// App holds the stateful Wails GUI backend.
type App struct {
	ctx      context.Context
	repo     string
	workRoot string
	emit     EmitFunc

	mu         sync.Mutex
	distros    []core.Distro
	phoneState scan.Result
	settings   setup.Settings
	busy       bool
	activeTask string
	cancelTask context.CancelFunc
	ptyWriter  io.WriteCloser
	yesReplyCh chan string
}

// NewApp constructs a Wails GUI backend bound to repo and workRoot.
func NewApp(repo, workRoot string) (*App, error) {
	if repo == "" {
		repo = core.RepoRoot()
	}
	if workRoot == "" {
		workRoot = core.WorkRoot(repo)
	}
	distros, err := core.LoadDistros(repo)
	if err != nil {
		return nil, err
	}
	sys, when := scan.Recall(workRoot)
	return &App{
		repo:       repo,
		workRoot:   workRoot,
		distros:    distros,
		phoneState: scan.Result{Mode: "none", System: sys, Seen: when},
	}, nil
}

// Startup is invoked by Wails when the desktop window initializes.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	if a.emit == nil {
		a.emit = func(event string, data any) {
			if a.ctx != nil {
				wailsruntime.EventsEmit(a.ctx, event, data)
			}
		}
	}
}

// Shutdown cancels any active background task or PTY process when the window closes.
func (a *App) Shutdown(_ context.Context) {
	a.StopTask()
}

// SetEmitter overrides event delivery (used by headless unit tests).
func (a *App) SetEmitter(fn EmitFunc) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.emit = fn
}

func (a *App) send(event string, data any) {
	a.mu.Lock()
	fn := a.emit
	a.mu.Unlock()
	if fn != nil {
		fn(event, data)
	}
}

func (a *App) findDistro(folder string) (core.Distro, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, d := range a.distros {
		if d.Folder == folder || d.Name == folder {
			return d, true
		}
	}
	if len(a.distros) > 0 {
		return a.distros[0], true
	}
	return core.Distro{}, false
}

func (a *App) phoneViewLocked() PhoneView {
	r := a.phoneState
	return PhoneView{
		Mode:        r.Mode,
		ModeText:    phone.Modes[r.Mode],
		System:      r.System,
		SystemLabel: scan.Systems[r.System],
		Detail:      r.Detail,
		Guess:       r.Guess,
		Seen:        r.Seen,
		Description: scan.Describe(r),
	}
}

// GetState returns the full GUI snapshot (distros, phone state, disk free, session status).
func (a *App) GetState() StateSnapshot {
	a.mu.Lock()
	defer a.mu.Unlock()

	freeGB, _ := core.DiskFreeGB(a.workRoot)
	dViews := make([]DistroView, 0, len(a.distros))
	for _, d := range a.distros {
		built, total := core.BuiltCount(d)
		modes := make([]InstallModeView, 0, len(d.Modes))
		for i, m := range d.Modes {
			modes = append(modes, InstallModeView{
				Index:     i,
				Name:      m.Name,
				About:     m.About,
				NeedsSlot: m.NeedsSlot,
				Fit:       scan.Fit(m, a.phoneState.System),
				Leaves:    m.Leaves,
			})
		}
		imgBuilt := flash.ImageBuilt(d, a.workRoot)
		nextNum, nextMsg := tui.NextRecommendedStep(d, a.settings, a.phoneState.Mode, imgBuilt)
		dViews = append(dViews, DistroView{
			Order:       d.Order,
			Folder:      d.Folder,
			Name:        d.Name,
			Status:      d.Status,
			About:       d.About,
			Built:       built,
			Total:       total,
			Ready:       core.ReadyToInstall(d),
			HasBuild:    d.Build != "",
			HasImage:    d.Image != "",
			ImageBuilt:  imgBuilt,
			NextStepNum: nextNum,
			NextStepMsg: nextMsg,
			Plan:        d.Plan,
			Modes:       modes,
		})
	}

	sysChoices := make([]SystemChoice, 0, len(scan.SystemOrder))
	for _, id := range scan.SystemOrder {
		sysChoices = append(sysChoices, SystemChoice{ID: id, Label: scan.Systems[id]})
	}

	return StateSnapshot{
		Repo:          a.repo,
		WorkRoot:      a.workRoot,
		DiskFreeGB:    freeGB,
		MinBuildGB:    core.MinBuildFreeGB,
		PasswordState: a.settings.Summary(),
		PasswordSet:   a.settings.Configured,
		SSHOn:         a.settings.SSH != "off",
		Busy:          a.busy,
		ActiveTask:    a.activeTask,
		Phone:         a.phoneViewLocked(),
		Distros:       dViews,
		Systems:       sysChoices,
		DiscoveredKey: setup.DiscoverPublicKeys(),
	}
}

// GetActions returns all 10 workflow steps with availability and live tips for folder.
func (a *App) GetActions(folder string) []ActionView {
	d, ok := a.findDistro(folder)
	if !ok {
		return nil
	}
	a.mu.Lock()
	st := a.settings
	root := a.workRoot
	a.mu.Unlock()

	out := make([]ActionView, 0, len(tui.Actions))
	for _, act := range tui.Actions {
		avail := act.Available(d)
		badge := act.Badge
		if !avail {
			badge = "N/A"
		}
		out = append(out, ActionView{
			Num:       act.Num,
			Hotkey:    act.Hotkey,
			Key:       act.Key,
			Name:      act.Name,
			Badge:     badge,
			Available: avail,
			What:      act.What,
			Safety:    act.Safety,
			Tip:       act.DynamicTip(d, st, root),
		})
	}
	return out
}

// ScanPhone probes the connected phone asynchronously (or synchronously when called from JS).
func (a *App) ScanPhone() PhoneView {
	res := scan.Scan(scan.Deps{
		Listening: firstboot.Listening,
		Release:   func() string { return scan.ReadRelease(firstboot.KeyPath(a.workRoot)) },
		Banner:    scan.ReadBanner,
		Root:      a.workRoot,
	})
	a.mu.Lock()
	a.phoneState = res
	pv := a.phoneViewLocked()
	a.mu.Unlock()
	a.send("phone:updated", pv)
	return pv
}

// SetPhoneSystem lets the user manually remember/override the installed OS in workshop/phone-system.json.
func (a *App) SetPhoneSystem(systemID string) (PhoneView, error) {
	if _, ok := scan.Systems[systemID]; !ok {
		return PhoneView{}, fmt.Errorf("unknown system ID: %s", systemID)
	}
	if err := scan.Remember(systemID, a.workRoot); err != nil {
		return PhoneView{}, err
	}
	a.mu.Lock()
	a.phoneState.System = systemID
	a.phoneState.Seen = ""
	pv := a.phoneViewLocked()
	a.mu.Unlock()
	a.send("phone:updated", pv)
	return pv, nil
}

// CheckComputer runs read-only host tool, disk headroom, and fastboot/adb checks.
func (a *App) CheckComputer() []string {
	lines := []string{"Computer:"}
	for _, tc := range core.CheckTools(nil, nil) {
		st := "MISSING"
		if tc.Found {
			st = "found"
		}
		lines = append(lines, fmt.Sprintf("  %-10s %s", tc.Name+":", st))
	}
	if freeGB, err := core.DiskFreeGB(a.workRoot); err == nil {
		warn := ""
		if freeGB < core.MinBuildFreeGB {
			warn = fmt.Sprintf("  (LOW — need >= %.0f GiB to build)", core.MinBuildFreeGB)
		}
		lines = append(lines, fmt.Sprintf("  disk free: %.1f GiB under %s%s", freeGB, a.workRoot, warn))
	}
	lines = append(lines, "")
	_, phoneMsgs := core.CheckPhone(nil)
	lines = append(lines, phoneMsgs...)
	return lines
}

// GetPlan returns the formatted install plan lines for folder.
func (a *App) GetPlan(folder string) []string {
	d, ok := a.findDistro(folder)
	if !ok {
		return []string{"Distro not found."}
	}
	return core.Plan(d)
}

// ConfigureSetup hashes the password, sets optional ROOTFS_SIZE (GB), and stages authorized_keys.
func (a *App) ConfigureSetup(sshOn bool, password, confirm, extraKeyPath string, rootfsSizeGB int) ([]string, error) {
	st, notes, err := setup.Configure(a.workRoot, sshOn, password, confirm, extraKeyPath, rootfsSizeGB)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.settings = st
	a.mu.Unlock()
	return notes, nil
}

func (a *App) beginTask(name string) (context.Context, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.busy {
		return nil, fmt.Errorf("another task is already running (%s)", a.activeTask)
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.busy = true
	a.activeTask = name
	a.cancelTask = cancel
	return ctx, nil
}

func (a *App) finishTask() {
	a.mu.Lock()
	a.busy = false
	a.activeTask = ""
	a.cancelTask = nil
	a.ptyWriter = nil
	a.yesReplyCh = nil
	a.mu.Unlock()
}

// StopTask cancels the active streaming task or sends SIGINT to the running PTY process.
func (a *App) StopTask() {
	a.mu.Lock()
	cancel := a.cancelTask
	w := a.ptyWriter
	yesCh := a.yesReplyCh
	a.mu.Unlock()
	if yesCh != nil {
		select {
		case yesCh <- "NO":
		default:
		}
	}
	if w != nil {
		_, _ = io.WriteString(w, "\x03")
	}
	if cancel != nil {
		cancel()
	}
}

// SendInput writes one line of user input to the active PTY (YES confirmation, sudo/ssh password, etc.).
func (a *App) SendInput(text string) error {
	a.mu.Lock()
	yesCh := a.yesReplyCh
	w := a.ptyWriter
	a.mu.Unlock()
	if yesCh != nil {
		select {
		case yesCh <- strings.TrimSpace(text):
			a.mu.Lock()
			a.yesReplyCh = nil
			a.mu.Unlock()
			return nil
		default:
		}
	}
	if w == nil {
		return fmt.Errorf("no interactive process is waiting for input")
	}
	_, err := io.WriteString(w, text+"\n")
	return err
}

// StartVerifyFiles hashes every checksum group for folder and streams real byte-rate progress events.
func (a *App) StartVerifyFiles(folder string) error {
	d, ok := a.findDistro(folder)
	if !ok {
		return fmt.Errorf("distro not found")
	}
	ctx, err := a.beginTask("Verify files")
	if err != nil {
		return err
	}
	a.send("task:update", TaskEvent{Kind: "start", Task: "files", Label: "Verifying SHA-256 checksums..."})

	go func() {
		defer a.finishTask()
		if len(d.Files) == 0 {
			a.send("task:update", TaskEvent{Kind: "log", Line: "No files are listed for this distro yet."})
			a.send("task:update", TaskEvent{Kind: "done", Task: "files", Label: "No files listed", OK: true, Percent: 100, HasPercent: true})
			return
		}
		allOK := true
		totalGroups := len(d.Files)
		for gi, grp := range d.Files {
			if ctx.Err() != nil {
				a.send("task:update", TaskEvent{Kind: "done", Task: "files", Label: "Cancelled", OK: false})
				return
			}
			startT := time.Now()
			lastEmit := time.Time{}
			ok, lines := core.VerifyGroup(grp, a.repo, a.workRoot, func(file string, done, total int64) {
				now := time.Now()
				if done < total && now.Sub(lastEmit) < 70*time.Millisecond {
					return
				}
				lastEmit = now
				frac := 1.0
				if total > 0 {
					frac = float64(done) / float64(total)
				}
				pct := 100.0 * (float64(gi) + frac) / float64(totalGroups)
				mbps := 0.0
				if sec := now.Sub(startT).Seconds(); sec > 0.01 {
					mbps = (float64(done) / (1024 * 1024)) / sec
				}
				a.send("task:update", TaskEvent{
					Kind:       "progress",
					Task:       "files",
					Label:      fmt.Sprintf("SHA-256 [%d/%d] %s (%.0f MB/s)", gi+1, totalGroups, file, mbps),
					Percent:    pct,
					HasPercent: true,
				})
			})
			if !ok {
				allOK = false
			}
			for _, l := range lines {
				a.send("task:update", TaskEvent{Kind: "log", Line: l})
			}
		}
		lbl := "All checksums verified"
		if !allOK {
			lbl = "Some files are missing or mismatched — see output"
		}
		a.send("task:update", TaskEvent{Kind: "done", Task: "files", Label: lbl, OK: allOK, Percent: 100, HasPercent: true})
	}()
	return nil
}

// StartFetchFiles downloads missing pinned files for folder with live MB/s progress and SHA-256 verification.
func (a *App) StartFetchFiles(folder string) error {
	d, ok := a.findDistro(folder)
	if !ok {
		return fmt.Errorf("distro not found")
	}
	ctx, err := a.beginTask("Download missing files")
	if err != nil {
		return err
	}
	a.send("task:update", TaskEvent{Kind: "start", Task: "fetch", Label: "Checking & downloading missing files for " + d.Name + "..."})

	go func() {
		defer a.finishTask()
		sum, ferr := fetch.FetchDistro(ctx, d, fetch.Options{
			Repo:     a.repo,
			WorkRoot: a.workRoot,
			OnProgress: func(p fetch.Progress) {
				pct := 0.0
				if p.Total > 0 {
					pct = float64(p.Done) / float64(p.Total)
				}
				overall := 100.0 * (float64(p.GroupIndex) + pct) / float64(max(1, p.GroupTotal))
				a.send("task:update", TaskEvent{
					Kind:       "progress",
					Task:       "fetch",
					Label:      fmt.Sprintf("FETCH [%d/%d] %s (%.1f MB/s)", p.GroupIndex+1, p.GroupTotal, p.File, p.MBPerSec),
					Percent:    overall,
					HasPercent: true,
				})
			},
			OnLog: func(line string) {
				a.send("task:update", TaskEvent{Kind: "log", Line: line})
			},
		})
		if ctx.Err() != nil {
			a.send("task:update", TaskEvent{Kind: "done", Task: "fetch", Label: "Download cancelled", OK: false})
			return
		}
		if ferr != nil {
			a.send("task:update", TaskEvent{Kind: "done", Task: "fetch", Label: ferr.Error(), OK: false})
			return
		}
		lbl := fmt.Sprintf("Downloaded %d · Verified %d · Manual %d", sum.Downloaded, sum.Verified, sum.Manual)
		a.send("task:update", TaskEvent{Kind: "done", Task: "fetch", Label: lbl, OK: sum.Manual == 0, Percent: 100, HasPercent: true})
	}()
	return nil
}

// StartBuild streams the distro's userdata build script over a PTY with live 5-stage progress.
func (a *App) StartBuild(folder string) error {
	d, ok := a.findDistro(folder)
	if !ok || d.Build == "" {
		return fmt.Errorf("there is no image builder for this distro yet")
	}
	if freeGB, err := core.DiskFreeGB(a.workRoot); err == nil && freeGB < core.MinBuildFreeGB {
		return fmt.Errorf("only %.1f GiB free under %s (need at least %.0f GiB)", freeGB, a.workRoot, core.MinBuildFreeGB)
	}
	ctx, err := a.beginTask("Build userdata image")
	if err != nil {
		return err
	}
	a.mu.Lock()
	st := a.settings
	a.mu.Unlock()

	a.send("task:update", TaskEvent{Kind: "start", Task: "build", Label: "Building " + d.Name + " userdata image..."})

	go func() {
		defer a.finishTask()
		logPath, _ := flash.NewLog("build", a.workRoot)
		if !st.Configured {
			a.send("task:update", TaskEvent{Kind: "log", Line: "Note: no password set in this session — image will keep default password 1234."})
		}
		env := append(os.Environ(), "WORK_ROOT="+a.workRoot)
		env = append(env, st.EnvVars()...)
		cmds := [][]string{{"bash", filepath.Join(a.repo, d.Build)}}
		code := stream.RunPTY(ctx, cmds, env, "", logPath, func(ev stream.Event) {
			if ev.Line != "" {
				a.send("task:update", TaskEvent{Kind: "log", Line: ev.Line})
			}
			if ev.HasPercent || ev.Label != "" {
				a.send("task:update", TaskEvent{
					Kind:       "progress",
					Task:       "build",
					Label:      ev.Label,
					Percent:    ev.Percent * 100,
					HasPercent: ev.HasPercent,
				})
			}
		})
		if ctx.Err() != nil {
			a.send("task:update", TaskEvent{Kind: "done", Task: "build", Label: "Build cancelled", OK: false, LogPath: logPath})
			return
		}
		if code != 0 {
			a.send("task:update", TaskEvent{Kind: "done", Task: "build", Label: fmt.Sprintf("Build failed (exit %d)", code), OK: false, LogPath: logPath})
			return
		}
		a.send("task:update", TaskEvent{Kind: "done", Task: "build", Label: "Image built & verified", OK: true, Percent: 100, HasPercent: true, LogPath: logPath})
	}()
	return nil
}

// StartInstall runs preflight (if !dry) and streams flash scripts over a PTY with sparse-chunk progress & YES prompts.
func (a *App) StartInstall(folder string, modeIndex int, dry bool) error {
	d, ok := a.findDistro(folder)
	if !ok || !core.ReadyToInstall(d) {
		return fmt.Errorf("installing is not available yet for this distro")
	}
	if modeIndex < 0 || modeIndex >= len(d.Modes) {
		return fmt.Errorf("invalid install mode index %d", modeIndex)
	}
	mode := d.Modes[modeIndex]
	a.mu.Lock()
	sys := a.phoneState.System
	a.mu.Unlock()
	if !dry && scan.Fit(mode, sys) == "not suitable" {
		return fmt.Errorf("blocked: %s does not fit %s — choose the mode marked [recommended]", mode.Name, scan.Systems[sys])
	}

	kind := "install"
	if dry {
		kind = "dry-run"
	}
	ctx, err := a.beginTask(strings.ToUpper(kind) + ": " + mode.Name)
	if err != nil {
		return err
	}
	a.send("task:update", TaskEvent{Kind: "start", Task: "install", Label: fmt.Sprintf("%s — %s", strings.ToUpper(kind), mode.Name)})

	go func() {
		defer a.finishTask()
		logPath, lerr := flash.NewLog(kind, a.workRoot)
		if lerr != nil {
			a.send("task:update", TaskEvent{Kind: "done", Task: "install", Label: lerr.Error(), OK: false})
			return
		}
		a.send("task:update", TaskEvent{Kind: "log", Line: fmt.Sprintf("%s\n%s\nLog: %s", mode.Name, mode.About, logPath)})

		if !dry {
			a.send("task:update", TaskEvent{Kind: "progress", Task: "install", Label: "Running preflight safety checks...", Percent: 5, HasPercent: true})
			ok, msgs := flash.Preflight(d, mode, a.workRoot, nil, func(file string, done, total int64) {
				if total > 0 {
					a.send("task:update", TaskEvent{
						Kind:       "progress",
						Task:       "install",
						Label:      fmt.Sprintf("Preflight SHA-256: %s (%.0f%%)", file, 100*float64(done)/float64(total)),
						Percent:    15 * float64(done) / float64(total),
						HasPercent: true,
					})
				}
			})
			for _, m := range msgs {
				a.send("task:update", TaskEvent{Kind: "log", Line: m})
			}
			if !ok {
				a.send("task:update", TaskEvent{Kind: "done", Task: "install", Label: "Preflight failed — nothing was written", OK: false, LogPath: logPath})
				return
			}
		}

		cmds := flash.Commands(d, mode, a.repo, a.workRoot)
		dryPrefix := "DRY_RUN=0 "
		if dry {
			dryPrefix = "DRY_RUN=1 "
		}
		code := stream.RunPTY(ctx, cmds, flash.ScriptEnv(dry, a.workRoot), dryPrefix, logPath, func(ev stream.Event) {
			if ev.Line != "" {
				a.send("task:update", TaskEvent{Kind: "log", Line: ev.Line})
			}
			if ev.Prompt != "" && ev.ReplyCh != nil {
				a.mu.Lock()
				a.yesReplyCh = ev.ReplyCh
				a.mu.Unlock()
				a.send("task:update", TaskEvent{
					Kind:   "prompt",
					Task:   "install",
					Label:  "WAITING FOR CONFIRMATION — Type YES",
					Prompt: ev.Prompt,
				})
				return
			}
			if ev.HasPercent || ev.Label != "" {
				a.send("task:update", TaskEvent{
					Kind:       "progress",
					Task:       "install",
					Label:      ev.Label,
					Percent:    ev.Percent * 100,
					HasPercent: ev.HasPercent,
				})
			}
		})

		if ctx.Err() != nil {
			a.send("task:update", TaskEvent{Kind: "done", Task: "install", Label: "Cancelled by user", OK: false, LogPath: logPath})
			return
		}
		if code != 0 {
			a.send("task:update", TaskEvent{Kind: "done", Task: "install", Label: fmt.Sprintf("Stopped with error (exit %d)", code), OK: false, LogPath: logPath})
			return
		}
		if dry {
			a.send("task:update", TaskEvent{Kind: "done", Task: "install", Label: "Dry run complete — nothing was written", OK: true, Percent: 100, HasPercent: true, LogPath: logPath})
			return
		}
		if mode.Leaves != "" {
			_ = scan.Remember(mode.Leaves, a.workRoot)
		}
		a.send("task:update", TaskEvent{
			Kind:       "done",
			Task:       "install",
			Label:      "Flash complete!",
			OK:         true,
			Percent:    100,
			HasPercent: true,
			AskReboot:  true,
			LogPath:    logPath,
		})
	}()
	return nil
}

// RebootAndWatch runs fastboot reboot and launches the 25-minute first-boot watcher.
func (a *App) RebootAndWatch(folder string) error {
	_ = exec.Command("fastboot", "reboot").Run()
	return a.StartWatch(folder)
}

// StartWatch monitors USB SSH (10.15.19.82:22) and Rescue Telnet (192.168.2.15:23) for 25 minutes.
func (a *App) StartWatch(folder string) error {
	d, ok := a.findDistro(folder)
	if !ok || d.Image == "" {
		return fmt.Errorf("watching is not set up for this distro")
	}
	ctx, err := a.beginTask("Watch first boot")
	if err != nil {
		return err
	}
	a.send("task:update", TaskEvent{Kind: "start", Task: "watch", Label: "Watching USB (10.15.19.82:22) — phone restarts twice..."})

	go func() {
		defer a.finishTask()
		total := 25 * time.Minute
		answered := firstboot.Watch(ctx, total, firstboot.Listening, func() bool {
			return firstboot.KeyLoginWorks(a.workRoot)
		}, func(st firstboot.WatchStatus) {
			pct := 0.0
			if st.Total > 0 {
				pct = 100.0 * float64(st.Elapsed) / float64(st.Total)
				if pct > 98 && st.State != "ssh" {
					pct = 98
				}
			}
			mins := int(st.Elapsed.Minutes())
			secs := int(st.Elapsed.Seconds()) % 60
			kind := "progress"
			if st.State == "rescue" {
				kind = "rescue"
			}
			logLine := ""
			if st.StateChanged {
				logLine = fmt.Sprintf("%s  %s", time.Now().Format("15:04:05"), st.Message)
			}
			a.send("task:update", TaskEvent{
				Kind:       kind,
				Task:       "watch",
				Label:      fmt.Sprintf("WATCH [%02d:%02d / 25:00] %s", mins, secs, st.Message),
				Line:       logLine,
				Percent:    pct,
				HasPercent: true,
			})
		}, nil, nil)

		if ctx.Err() != nil {
			a.send("task:update", TaskEvent{Kind: "done", Task: "watch", Label: "Watch cancelled", OK: false})
			return
		}
		if !answered {
			a.send("task:update", TaskEvent{
				Kind:  "log",
				Line:  "The phone did not answer. Note what the screen shows, then retry Watch or use Rescue tools.",
			})
			a.send("task:update", TaskEvent{Kind: "done", Task: "watch", Label: "Phone did not answer within 25 min", OK: false})
			return
		}
		a.send("task:update", TaskEvent{Kind: "progress", Task: "watch", Label: "SSH answered — running phone_checks.sh...", Percent: 95, HasPercent: true})
		ok, output := firstboot.CheckPhoneSystem(a.repo, a.workRoot)
		repPath, _ := flash.NewLog("report", a.workRoot)
		if repPath != "" {
			_ = os.WriteFile(repPath, []byte(output), 0o644)
		}
		a.send("task:update", TaskEvent{Kind: "log", Line: output})
		lbl := "Checks finished — scrubbed report saved"
		if !ok {
			lbl = "SSH answered but check could not log in"
		}
		a.send("task:update", TaskEvent{Kind: "done", Task: "watch", Label: lbl, OK: ok, Percent: 100, HasPercent: true, LogPath: repPath})
	}()
	return nil
}

// runInteractivePTY runs one interactive command (reboot/grow/telnet) inside a PTY wired to SendInput.
func (a *App) runInteractivePTY(taskKey, label string, argv []string) error {
	ctx, err := a.beginTask(label)
	if err != nil {
		return err
	}
	a.send("task:update", TaskEvent{Kind: "start", Task: taskKey, Label: label})
	a.send("task:update", TaskEvent{Kind: "log", Line: "$ " + strings.Join(argv, " ")})

	go func() {
		defer a.finishTask()
		cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
		ptmx, perr := pty.Start(cmd)
		if perr != nil {
			a.send("task:update", TaskEvent{Kind: "log", Line: fmt.Sprintf("Failed to launch: %v", perr)})
			a.send("task:update", TaskEvent{Kind: "done", Task: taskKey, Label: "Failed to start", OK: false})
			return
		}
		a.mu.Lock()
		a.ptyWriter = ptmx
		a.mu.Unlock()

		buf := make([]byte, 4096)
		for {
			n, rerr := ptmx.Read(buf)
			if n > 0 {
				clean := stream.StripANSI(string(buf[:n]))
				lines := strings.Split(strings.ReplaceAll(clean, "\r\n", "\n"), "\n")
				for _, l := range lines {
					if l == "" {
						continue
					}
					lower := strings.ToLower(l)
					isPw := strings.Contains(lower, "password")
					a.send("task:update", TaskEvent{Kind: "log", Line: l, Password: isPw})
				}
			}
			if rerr != nil {
				break
			}
		}
		_ = ptmx.Close()
		runErr := cmd.Wait()
		if ctx.Err() != nil {
			a.send("task:update", TaskEvent{Kind: "done", Task: taskKey, Label: "Stopped", OK: false})
			return
		}
		if runErr != nil {
			a.send("task:update", TaskEvent{Kind: "done", Task: taskKey, Label: fmt.Sprintf("Exited with error: %v", runErr), OK: false})
			return
		}
		a.send("task:update", TaskEvent{Kind: "done", Task: taskKey, Label: label + " finished", OK: true, Percent: 100, HasPercent: true})
	}()
	return nil
}

// RebootToBootloader detects the phone's current mode and reboots it into fastboot bootloader when possible.
func (a *App) RebootToBootloader() error {
	mode := phone.Detect(nil, firstboot.Listening)
	a.mu.Lock()
	sys := a.phoneState.System
	a.mu.Unlock()

	switch mode {
	case "bootloader":
		a.send("task:update", TaskEvent{Kind: "log", Line: phone.Modes["bootloader"]})
		return nil
	case "fastbootd":
		return a.runInteractivePTY("mode", "Rebooting from fastbootd to bootloader", []string{"fastboot", "reboot", "bootloader"})
	case "android", "recovery", "sideload":
		if mode != "sideload" {
			if ok := phone.Is2a(nil); ok != nil && !*ok {
				return fmt.Errorf("connected Android device is not a Nothing Phone (2a); refusing to reboot")
			}
		}
		return a.runInteractivePTY("mode", "Rebooting Android/recovery to bootloader", []string{"adb", "reboot", "bootloader"})
	case "linux":
		user := scan.DefaultUser(sys)
		return a.runInteractivePTY("mode", fmt.Sprintf("Rebooting Linux (%s) to bootloader via SSH", user), phone.LinuxCommand(user, firstboot.KeyPath(a.workRoot)))
	default:
		return fmt.Errorf("%s\nUse hardware buttons:\n  1. %s\n  2. %s", phone.Modes[mode], phone.Buttons[0], phone.Buttons[1])
	}
}

// StartGrow uploads grow-system.py and runs it interactively inside the embedded PTY terminal.
func (a *App) StartGrow(sizeGB string) error {
	size := strings.TrimSpace(sizeGB)
	if size != "" {
		if _, err := strconv.Atoi(size); err != nil {
			return fmt.Errorf("size must be a whole number in GB (or blank for maximum safe size)")
		}
	}
	scriptPath := filepath.Join(a.repo, "common", "installer", "grow-system.py")
	script, err := os.ReadFile(scriptPath)
	if err != nil {
		return fmt.Errorf("cannot read grow-system.py: %w", err)
	}
	sshBase := []string{
		"ssh", "-i", firstboot.KeyPath(a.workRoot),
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "LogLevel=ERROR",
	}
	target := fmt.Sprintf("droidian@%s", phone.PhoneIP)
	up := exec.Command(sshBase[0], append(append([]string{}, sshBase[1:]...), target, "cat > .n2a-grow.py")...)
	up.Stdin = strings.NewReader(string(script))
	if out, uerr := up.CombinedOutput(); uerr != nil {
		return fmt.Errorf("failed to upload grow-system.py over SSH: %v (%s)", uerr, strings.TrimSpace(string(out)))
	}
	remoteCmd := "sudo python3 -I .n2a-grow.py"
	if size != "" {
		remoteCmd += " " + size
	}
	remoteCmd += "; r=$?; rm -f .n2a-grow.py; exit $r"
	argv := append(append([]string{}, sshBase...), "-t", target, remoteCmd)
	return a.runInteractivePTY("grow", "Growing Droidian system storage", argv)
}

// StartRescueTelnet opens telnet 192.168.2.15 in the interactive embedded PTY terminal.
func (a *App) StartRescueTelnet() error {
	return a.runInteractivePTY("rescue", "Rescue shell (telnet "+phone.RescueIP+")", []string{"telnet", phone.RescueIP})
}

// PullCrashLogs pulls scrubbed pstore + journalctl logs over SSH and returns lines.
func (a *App) PullCrashLogs() ([]string, error) {
	_, lines, err := rescue.PullCrashLogs(a.workRoot)
	return lines, err
}

// ExportBugReport creates a scrubbed bug-report bundle in workshop/logs/ and returns summary lines.
func (a *App) ExportBugReport() ([]string, error) {
	_, lines, err := rescue.ExportBugReport(a.repo, a.workRoot)
	return lines, err
}

// ListLogs lists saved installer logs in workshop/logs/ newest first.
func (a *App) ListLogs() []LogEntry {
	paths := flash.ListLogs(a.workRoot)
	out := make([]LogEntry, 0, len(paths))
	for _, p := range paths {
		info, err := os.Stat(p)
		var sz int64
		mod := ""
		if err == nil {
			sz = info.Size()
			mod = info.ModTime().Format("2006-01-02 15:04:05")
		}
		out = append(out, LogEntry{
			Name:     filepath.Base(p),
			Path:     p,
			Size:     sz,
			Modified: mod,
		})
	}
	return out
}

// ReadLog reads one log file inside workshop/logs/ (refuses paths outside workshop/logs/).
func (a *App) ReadLog(name string) (string, error) {
	clean := filepath.Base(name)
	full := filepath.Join(a.workRoot, "logs", clean)
	raw, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// ListBackups returns verified backup directories discovered under workshop/backup/.
func (a *App) ListBackups() []backup.Entry {
	return backup.ListBackups(a.workRoot)
}

// VerifyBackup runs SHA-256 + IMEI identity + never-restore checks on one backup folder name.
func (a *App) VerifyBackup(name string) (backup.VerifyResult, error) {
	clean := filepath.Base(name)
	dir := filepath.Join(a.workRoot, "backup", clean)
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return backup.VerifyResult{}, fmt.Errorf("backup folder not found: %s", clean)
	}
	return backup.VerifyBackup(dir, nil), nil
}

// StartPartitionBackup streams droidian/scripts/05-backup-partitions.sh live over a PTY.
// Real runs (dry=false) require confirm == "YES" enforced in the backend.
func (a *App) StartPartitionBackup(dry, includeSuper bool, confirm string) error {
	if !dry && strings.TrimSpace(confirm) != "YES" {
		return fmt.Errorf("real partition backup requires explicit backend confirmation (confirm must be 'YES')")
	}
	label := "Partition backup (Dry Run)"
	kind := "backup-dry"
	dryPrefix := "DRY_RUN=1 "
	if !dry {
		label = "Partition backup (Real)"
		kind = "backup"
		dryPrefix = "DRY_RUN=0 "
	}
	ctx, err := a.beginTask(label)
	if err != nil {
		return err
	}
	a.send("task:update", TaskEvent{Kind: "start", Task: "backup", Label: label})

	go func() {
		defer a.finishTask()
		logPath, _ := flash.NewLog(kind, a.workRoot)
		cmd, env := backup.BackupCommand(a.repo, a.workRoot, dry, includeSuper)
		code := stream.RunPTY(ctx, [][]string{cmd}, env, dryPrefix, logPath, func(ev stream.Event) {
			if ev.Line != "" {
				a.send("task:update", TaskEvent{Kind: "log", Line: ev.Line})
			}
		})
		ok := code == 0 && ctx.Err() == nil
		lbl := label + " complete"
		if !ok {
			lbl = fmt.Sprintf("%s stopped (exit %d)", label, code)
		}
		a.send("task:update", TaskEvent{Kind: "done", Task: "backup", Label: lbl, OK: ok, Percent: 100, HasPercent: true, LogPath: logPath})
	}()
	return nil
}
