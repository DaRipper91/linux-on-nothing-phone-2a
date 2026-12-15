// Package tui implements the Nothing OS-themed Bubble Tea TUI for the Nothing Phone (2a) installer.
package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/backup"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/fetch"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/firstboot"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/flash"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/rescue"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/scan"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/setup"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/stream"
)

type screenKind int

const (
	screenMain screenKind = iota
	screenHelp
	screenViewer
	screenScanFix
	screenInstallSystem
	screenInstallMode
	screenInstallHow
	screenSetupForm
	screenLogPicker
	screenRescueMenu
	screenConfirmYES
	screenPostFlashReboot
	screenUnlockGuide
)

// Options controls startup flags for the TUI.
type Options struct {
	Repo     string
	WorkRoot string
	Theme    string
	NoAnim   bool
	NoScan   bool // used in tests/dumps to avoid touching USB on startup
}

// Async messages
type glyphTickMsg time.Time

type scanDoneMsg struct {
	res scan.Result
}

type checkDoneMsg struct {
	title string
	lines []string
	key   string
}

type progressUpdateMsg struct {
	label      string
	percent    float64
	hasPercent bool
	logLine    string
	rescue     bool
}

type ptyPromptMsg struct {
	prompt  string
	replyCh chan string
}

type taskFinishedMsg struct {
	key        string
	title      string
	lines      []string
	openLog    bool
	askReboot  bool
	rescan     bool
	logPath    string
}

type execFinishedMsg struct {
	key              string
	title            string
	lines            []string
	rescan           bool
	continueRealExec bool
	bootReady        bool
}

// Model is the Bubble Tea state machine for the Nothing Phone (2a) installer.
type Model struct {
	repo       string
	workRoot   string
	distros    []core.Distro
	distroIdx  int
	cursor     int
	width      int
	height     int
	themeIdx   int
	anim       bool
	glyphFrame int

	screen screenKind
	busy   bool
	scanOK bool
	phone  scan.Result

	settings setup.Settings
	doneKeys map[string]bool

	// Live progress + streaming log
	spin        spinner.Model
	prog        progress.Model
	taskLabel   string
	rescueAlert string
	logs        []string
	progressCh  chan tea.Msg
	taskCancel  context.CancelFunc

	// In-TUI YES confirmation modal state (for PTY flash scripts)
	yesPromptText string
	yesInput      textinput.Model
	yesReplyCh    chan string

	// Post-flash reboot prompt state
	postFlashLog string

	// Sub-screen state
	viewerTitle string
	viewerLines []string
	vp          viewport.Model

	subItems  []string
	subAbouts []string
	subBadges []string
	subKeys   []string
	subCursor int
	subTitle  string
	subNote   string

	// Install flow state
	installSystem string
	installMode   core.InstallMode
	installFit    string

	// Setup form state
	setupSSH      bool
	setupSizeIdx  int // index into setup.AllowedRootfsSizes
	setupPass     textinput.Model
	setupConfirm  textinput.Model
	setupKeyInput textinput.Model
	setupDiscKeys []string
	setupKeyIdx   int
	setupFocus    int // 0=SSH, 1=Size, 2=Pass, 3=Confirm, 4=Key, 5=Save
	setupErr      string

	// Log picker state
	logFiles []string

	// Shared storage for interactiveExec return values
	execLines     []string
	execBootReady bool
}

// New constructs the Bubble Tea Model from repository manifests.
func New(opts Options) (Model, error) {
	repo := opts.Repo
	if repo == "" {
		repo = core.RepoRoot()
	}
	root := opts.WorkRoot
	if root == "" {
		root = core.WorkRoot(repo)
	}
	distros, err := core.LoadDistros(repo)
	if err != nil {
		return Model{}, err
	}
	tIdx := ThemeIndex(opts.Theme)
	th := themes[tIdx]

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	if !th.ASCIIOnly {
		sp.Style = lipgloss.NewStyle().Foreground(th.Info)
	}

	pr := newProgressBar(th, 44)

	passIn := textinput.New()
	passIn.Placeholder = "e.g. 246810 (digits easiest on lock screen)"
	passIn.EchoMode = textinput.EchoPassword
	passIn.EchoCharacter = '•'
	passIn.Width = 42

	confIn := textinput.New()
	confIn.Placeholder = "re-enter password"
	confIn.EchoMode = textinput.EchoPassword
	confIn.EchoCharacter = '•'
	confIn.Width = 42

	keyIn := textinput.New()
	keyIn.Placeholder = "optional path to ~/.ssh/id_ed25519.pub (Enter to skip)"
	keyIn.Width = 52

	yesIn := textinput.New()
	yesIn.Placeholder = "Type YES and press Enter (or Esc to abort)"
	yesIn.Width = 44

	vp := viewport.New(80, 20)

	m := Model{
		repo:          repo,
		workRoot:      root,
		distros:       distros,
		width:         124,
		height:        34,
		themeIdx:      tIdx,
		anim:          !opts.NoAnim && !th.ASCIIOnly,
		phone:         scan.Result{Mode: "none"},
		doneKeys:      map[string]bool{},
		spin:          sp,
		prog:          pr,
		taskLabel:     "Ready — select a step with ↑/↓ or 1-9/0 and press Enter",
		logs: []string{
			fmt.Sprintf("Loaded %d distros from %s", len(distros), repo),
			fmt.Sprintf("Workspace: %s  ·  Press ? for cheat sheet, x for rescue tools", root),
		},
		vp:            vp,
		yesInput:      yesIn,
		setupSSH:      true,
		setupPass:     passIn,
		setupConfirm:  confIn,
		setupKeyInput: keyIn,
	}
	if opts.NoScan {
		m.scanOK = true
	}
	return m, nil
}

func newProgressBar(th Theme, width int) progress.Model {
	var pr progress.Model
	if th.ASCIIOnly {
		pr = progress.New(progress.WithSolidFill("#ffffff"))
	} else {
		pr = progress.New(progress.WithGradient(th.GradStart, th.GradEnd))
	}
	pr.Width = max(20, width)
	return pr
}

func (m Model) theme() Theme {
	return themes[m.themeIdx]
}

func (m Model) currentDistro() core.Distro {
	if len(m.distros) == 0 {
		return core.Distro{Name: "None", About: "No installer.json manifests found"}
	}
	return m.distros[m.distroIdx]
}

func (m *Model) appendLog(line string) {
	m.logs = append(m.logs, line)
	if len(m.logs) > 250 {
		m.logs = m.logs[len(m.logs)-250:]
	}
}

func (m *Model) openViewer(title string, lines []string) {
	m.viewerTitle = title
	m.viewerLines = lines
	m.vp.Width = max(40, m.width-8)
	m.vp.Height = max(8, m.height-10)
	m.vp.SetContent(strings.Join(lines, "\n"))
	m.vp.GotoTop()
	m.screen = screenViewer
}

func glyphTickCmd() tea.Cmd {
	return tea.Tick(320*time.Millisecond, func(t time.Time) tea.Msg { return glyphTickMsg(t) })
}

func waitProgressMsg(ch chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return nil
		}
		return msg
	}
}

func (m Model) scanCmd() tea.Cmd {
	root := m.workRoot
	return func() tea.Msg {
		res := scan.Scan(scan.Deps{
			Listening: firstboot.Listening,
			Release:   func() string { return scan.ReadRelease(firstboot.KeyPath(root)) },
			Banner:    scan.ReadBanner,
			Root:      root,
		})
		return scanDoneMsg{res: res}
	}
}

// Init launches background timers and initial non-blocking phone scan.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spin.Tick}
	if m.anim {
		cmds = append(cmds, glyphTickCmd())
	}
	if !m.scanOK {
		cmds = append(cmds, m.scanCmd())
	}
	return tea.Batch(cmds...)
}

func (m *Model) startCheckComputer() tea.Cmd {
	m.busy = true
	m.taskLabel = "Checking host tools, disk space, and USB phone..."
	root := m.workRoot
	return func() tea.Msg {
		lines := []string{"Computer:"}
		for _, tc := range core.CheckTools(nil, nil) {
			st := "MISSING"
			if tc.Found {
				st = "found"
			}
			lines = append(lines, fmt.Sprintf("  %-10s %s", tc.Name+":", st))
		}
		if freeGB, err := core.DiskFreeGB(root); err == nil {
			warn := ""
			if freeGB < core.MinBuildFreeGB {
				warn = fmt.Sprintf("  (LOW — need >= %.0f GiB to build)", core.MinBuildFreeGB)
			}
			lines = append(lines, fmt.Sprintf("  disk free: %.1f GiB under %s%s", freeGB, root, warn))
		}
		lines = append(lines, "")
		_, phoneMsgs := core.CheckPhone(nil)
		lines = append(lines, phoneMsgs...)
		return checkDoneMsg{title: "Check computer and phone", lines: lines, key: "check"}
	}
}

func (m *Model) startVerifyFiles() tea.Cmd {
	d := m.currentDistro()
	if len(d.Files) == 0 {
		m.openViewer(d.Name+": Check downloaded files", []string{"No files are listed for this distro yet."})
		return nil
	}
	m.busy = true
	m.rescueAlert = ""
	m.taskLabel = "Verifying SHA-256 checksums..."
	ch := make(chan tea.Msg, 64)
	m.progressCh = ch
	repo, root := m.repo, m.workRoot

	go func() {
		defer close(ch)
		var allLines []string
		totalGroups := len(d.Files)
		for gi, grp := range d.Files {
			startT := time.Now()
			lastEmit := time.Time{}
			_, lines := core.VerifyGroup(grp, repo, root, func(file string, done, total int64) {
				now := time.Now()
				if done < total && now.Sub(lastEmit) < 80*time.Millisecond {
					return
				}
				lastEmit = now
				frac := 1.0
				if total > 0 {
					frac = float64(done) / float64(total)
				}
				overall := (float64(gi) + frac) / float64(totalGroups)
				mbps := 0.0
				if sec := now.Sub(startT).Seconds(); sec > 0.01 {
					mbps = (float64(done) / (1024 * 1024)) / sec
				}
				ch <- progressUpdateMsg{
					label:      fmt.Sprintf("SHA-256 [%d/%d] %s (%.0f MB/s)", gi+1, totalGroups, file, mbps),
					percent:    overall,
					hasPercent: true,
				}
			})
			allLines = append(allLines, lines...)
			for _, l := range lines {
				ch <- progressUpdateMsg{
					label:      fmt.Sprintf("Verified group %d/%d: %s", gi+1, totalGroups, grp.Label),
					percent:    float64(gi+1) / float64(totalGroups),
					hasPercent: true,
					logLine:    l,
				}
			}
		}
		ch <- taskFinishedMsg{
			key:     "files",
			title:   d.Name + ": Check downloaded files",
			lines:   allLines,
			openLog: true,
		}
	}()

	return tea.Batch(m.prog.SetPercent(0), waitProgressMsg(ch))
}

// startStreamBuild streams 60-build-userdata.sh over a PTY with live 5-stage progress bar.
func (m *Model) startStreamBuild() tea.Cmd {
	d := m.currentDistro()
	if d.Build == "" {
		m.openViewer(d.Name+": Build", []string{"There is no image builder for this distro yet."})
		return nil
	}
	if freeGB, err := core.DiskFreeGB(m.workRoot); err == nil && freeGB < core.MinBuildFreeGB {
		m.openViewer(d.Name+": Build cancelled", []string{
			"Insufficient disk space under " + m.workRoot,
			fmt.Sprintf("Available: %.1f GiB (need at least %.0f GiB to build safely).", freeGB, core.MinBuildFreeGB),
		})
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.taskCancel = cancel
	m.busy = true
	m.rescueAlert = ""
	m.taskLabel = fmt.Sprintf("BUILD %s — starting... (Esc to cancel)", d.Name)
	ch := make(chan tea.Msg, 128)
	m.progressCh = ch
	repo, root, st := m.repo, m.workRoot, m.settings

	go func() {
		defer close(ch)
		logPath, _ := flash.NewLog("build", root)
		if !st.Configured {
			ch <- progressUpdateMsg{logLine: "Note: no password set in this session — image would keep 1234."}
		}
		env := append(os.Environ(), "WORK_ROOT="+root)
		env = append(env, st.EnvVars()...)
		cmds := [][]string{{"bash", filepath.Join(repo, d.Build)}}
		var captured []string
		code := stream.RunPTY(ctx, cmds, env, "", logPath, func(ev stream.Event) {
			if ev.Line != "" {
				captured = append(captured, ev.Line)
			}
			ch <- progressUpdateMsg{
				label:      ev.Label,
				percent:    ev.Percent,
				hasPercent: ev.HasPercent,
				logLine:    ev.Line,
			}
		})
		if ctx.Err() != nil {
			ch <- taskFinishedMsg{key: "build", title: d.Name + ": Build cancelled", lines: []string{"Build stopped by user.", "Log: " + logPath}, openLog: true}
			return
		}
		head := "The image was built."
		if code != 0 {
			head = fmt.Sprintf("Building failed (exit %d). See %s", code, logPath)
		}
		lines := append([]string{head, "Log: " + logPath, ""}, captured...)
		ch <- taskFinishedMsg{key: "build", title: d.Name + ": Build userdata image", lines: lines, openLog: true}
	}()

	return tea.Batch(m.prog.SetPercent(0), waitProgressMsg(ch))
}

// startStreamInstall runs preflight (if real write) and streams all flash commands live over a PTY
// with fastboot sparse-chunk progress and in-TUI YES confirmation modals.
func (m *Model) startStreamInstall(dry bool) tea.Cmd {
	d := m.currentDistro()
	mode := m.installMode
	ctx, cancel := context.WithCancel(context.Background())
	m.taskCancel = cancel
	m.busy = true
	m.rescueAlert = ""
	kind := "install"
	if dry {
		kind = "dry-run"
	}
	m.taskLabel = fmt.Sprintf("%s: %s (Esc to cancel)", strings.ToUpper(kind), mode.Name)
	ch := make(chan tea.Msg, 128)
	m.progressCh = ch
	repo, root := m.repo, m.workRoot

	go func() {
		defer close(ch)
		logPath, err := flash.NewLog(kind, root)
		if err != nil {
			ch <- taskFinishedMsg{key: "install", title: "Install error", lines: []string{err.Error()}, openLog: true}
			return
		}
		var captured []string
		if !dry {
			ch <- progressUpdateMsg{label: "Running preflight checks (model, unlocked, battery, SHA-256)...", logLine: "Running preflight checks..."}
			ok, msgs := flash.Preflight(d, mode, root, nil, func(file string, done, total int64) {
				if total > 0 {
					ch <- progressUpdateMsg{
						label:      fmt.Sprintf("Preflight SHA-256: %s (%.0f%%)", file, 100*float64(done)/float64(total)),
						percent:    0.15 * float64(done) / float64(total),
						hasPercent: true,
					}
				}
			})
			captured = append(captured, msgs...)
			for _, msg := range msgs {
				ch <- progressUpdateMsg{logLine: msg}
			}
			if !ok {
				ch <- taskFinishedMsg{
					key:     "install",
					title:   d.Name + ": Preflight failed",
					lines:   append([]string{"Nothing was written.", ""}, msgs...),
					openLog: true,
					rescan:  true,
				}
				return
			}
		}

		cmds := flash.Commands(d, mode, repo, root)
		dryPrefix := "DRY_RUN=0 "
		if dry {
			dryPrefix = "DRY_RUN=1 "
		}
		code := stream.RunPTY(ctx, cmds, flash.ScriptEnv(dry, root), dryPrefix, logPath, func(ev stream.Event) {
			if ev.Line != "" {
				captured = append(captured, ev.Line)
			}
			if ev.Prompt != "" && ev.ReplyCh != nil {
				ch <- ptyPromptMsg{prompt: ev.Prompt, replyCh: ev.ReplyCh}
				return
			}
			ch <- progressUpdateMsg{
				label:      ev.Label,
				percent:    ev.Percent,
				hasPercent: ev.HasPercent,
				logLine:    ev.Line,
			}
		})

		if ctx.Err() != nil {
			ch <- taskFinishedMsg{key: "install", title: d.Name + ": Cancelled", lines: []string{"Stopped by user.", "Log: " + logPath}, openLog: true, rescan: true}
			return
		}
		if code != 0 {
			lines := append([]string{fmt.Sprintf("Stopped with an error (exit %d). See %s", code, logPath), ""}, captured...)
			ch <- taskFinishedMsg{key: "install", title: d.Name + ": Install stopped", lines: lines, openLog: true, rescan: true}
			return
		}
		if dry {
			lines := append([]string{fmt.Sprintf("Dry run finished; nothing was written. Log: %s", logPath), ""}, captured...)
			ch <- taskFinishedMsg{key: "install", title: d.Name + ": Dry run complete", lines: lines, openLog: true}
			return
		}
		if mode.Leaves != "" {
			_ = scan.Remember(mode.Leaves, root)
		}
		lines := append([]string{fmt.Sprintf("Written successfully. Log: %s", logPath), ""}, captured...)
		ch <- taskFinishedMsg{
			key:       "install",
			title:     d.Name + ": Flash complete",
			lines:     lines,
			askReboot: true,
			logPath:   logPath,
			rescan:    true,
		}
	}()

	return tea.Batch(m.prog.SetPercent(0), waitProgressMsg(ch))
}

func (m *Model) startWatch() tea.Cmd {
	d := m.currentDistro()
	if d.Image == "" {
		m.openViewer(d.Name+": Watch first boot", []string{"Watching is not set up for this distro."})
		return nil
	}
	if m.taskCancel != nil {
		m.taskCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.taskCancel = cancel
	m.busy = true
	m.rescueAlert = ""
	m.taskLabel = "Watching USB (10.15.19.82:22) — press Esc to cancel"
	ch := make(chan tea.Msg, 32)
	m.progressCh = ch
	repo, root := m.repo, m.workRoot

	go func() {
		defer close(ch)
		total := 25 * time.Minute
		answered := firstboot.Watch(ctx, total, firstboot.Listening, func() bool {
			return firstboot.KeyLoginWorks(root)
		}, func(st firstboot.WatchStatus) {
			pct := 0.0
			if st.Total > 0 {
				pct = float64(st.Elapsed) / float64(st.Total)
				if pct > 0.99 && st.State != "ssh" {
					pct = 0.99
				}
			}
			mins := int(st.Elapsed.Minutes())
			secs := int(st.Elapsed.Seconds()) % 60
			logLine := ""
			if st.StateChanged {
				logLine = fmt.Sprintf("%s  %s", time.Now().Format("15:04:05"), st.Message)
			}
			ch <- progressUpdateMsg{
				label:      fmt.Sprintf("WATCH [%02d:%02d / 25:00] %s", mins, secs, st.Message),
				percent:    pct,
				hasPercent: true,
				logLine:    logLine,
				rescue:     st.State == "rescue",
			}
		}, nil, nil)
		if ctx.Err() != nil {
			ch <- taskFinishedMsg{key: "watch", title: d.Name + ": Watch", lines: []string{"Watch cancelled."}}
			return
		}
		if !answered {
			ch <- taskFinishedMsg{
				key:   "watch",
				title: d.Name + ": Watch the phone and check it",
				lines: []string{
					"The phone did not answer. Note what the screen shows.",
					"Then choose 'Watch the phone and check it' again, or press 'x' for Rescue tools.",
				},
				openLog: true,
			}
			return
		}
		ch <- progressUpdateMsg{label: "SSH answered — running phone_checks.sh...", percent: 0.95, hasPercent: true, logLine: "SSH answered. Running phone_checks.sh..."}
		ok, output := firstboot.CheckPhoneSystem(repo, root)
		repPath, _ := flash.NewLog("report", root)
		if repPath != "" {
			_ = os.WriteFile(repPath, []byte(output), 0o644)
		}
		head := "SSH answered but the check could not log in."
		if ok {
			head = "Checks finished. Tip: run Step 10 (Grow system storage) if you want more than 8 GB."
		}
		lines := append([]string{head, fmt.Sprintf("Report, with identifiers removed: %s", repPath), ""}, strings.Split(output, "\n")...)
		ch <- taskFinishedMsg{
			key:     "watch",
			title:   d.Name + ": First-boot check report",
			lines:   lines,
			openLog: true,
			rescan:  true,
		}
	}()

	return tea.Batch(m.prog.SetPercent(0), waitProgressMsg(ch))
}

func (m *Model) openScanFix() {
	m.subTitle = "Scan result — correct the system if it is wrong"
	m.subNote = scan.Describe(m.phone)
	m.subItems = []string{"Keep this"}
	m.subKeys = []string{""}
	m.subAbouts = []string{"Keep the current detected/remembered system without changes."}
	m.subBadges = []string{"SAFE"}
	for _, k := range scan.SystemOrder {
		m.subItems = append(m.subItems, scan.Systems[k])
		m.subKeys = append(m.subKeys, k)
		m.subAbouts = append(m.subAbouts, fmt.Sprintf("Remember %s in workshop/phone-system.json so Install flags modes accurately.", scan.Systems[k]))
		m.subBadges = append(m.subBadges, "PC ONLY")
	}
	m.subCursor = 0
	m.screen = screenScanFix
}

func (m *Model) openRescueMenu() {
	backups := backup.ListBackups(m.workRoot)
	bNote := "none found"
	if len(backups) > 0 {
		bNote = fmt.Sprintf("%d found (latest: %s)", len(backups), backups[0].Name)
	}
	m.subTitle = "Rescue, Backup & Bug-Report Tools"
	m.subNote = fmt.Sprintf("Phone: %s · Backups: %s · Logs: %s", m.phone.Mode, bNote, filepath.Join(m.workRoot, "logs"))
	m.subItems = []string{
		"Open Rescue Telnet shell (192.168.2.15)",
		"Pull crash & boot logs over SSH (pstore + journalctl)",
		"Export scrubbed bug-report bundle (for XDA / GitHub)",
		"Verify latest partition backup (SHA-256 + IMEI check)",
		"Run partition backup (Dry Run via 05-backup-partitions.sh)",
		"Quick Repair startup files (slot a — keeps userdata)",
	}
	m.subKeys = []string{"telnet", "crash", "report", "verify-backup", "backup-dry", "repair"}
	m.subAbouts = []string{
		"Connects to the initramfs rescue shell at telnet 192.168.2.15 when a startup image cannot boot.",
		"Reads /sys/fs/pstore, journalctl -b -p err, and dmesg over USB SSH (10.15.19.82), scrubs identifiers, and saves to workshop/logs/.",
		"Bundles host tool status, disk space, phone-system.json, and up to 3 latest logs with MAC/IMEI/serial/IPs scrubbed.",
		"Verifies SHA256SUMS of the newest backup under workshop/backup/, checks all 7 IMEI/radio identity partitions, and flags preloader/lk as copy-only.",
		"Runs droidian/scripts/05-backup-partitions.sh with DRY_RUN=1 (requires adb root or recovery) to preview what would be backed up.",
		"Jumps straight to Droidian's 'Repair the startup files' mode (rewrites boot/init_boot/vendor_boot/vbmeta on slot a, keeps your data).",
	}
	m.subBadges = []string{"SAFE", "SAFE", "PC ONLY", "SAFE", "SAFE", "WRITES PHONE"}
	m.subCursor = 0
	m.screen = screenRescueMenu
}

func (m *Model) openInstallFlow() {
	d := m.currentDistro()
	if !core.ReadyToInstall(d) {
		m.openViewer(d.Name+": Install", []string{
			"Installing is not available yet.",
			"",
			"The steps marked NOT BUILT YET in the plan must be built first.",
		})
		return
	}
	if m.phone.System != "" {
		m.installSystem = m.phone.System
		m.openInstallModePicker()
		return
	}
	keys := m.phone.Guess
	if len(keys) == 0 {
		keys = scan.SystemOrder
	}
	m.subTitle = "What is on the phone right now?"
	m.subNote = scan.Describe(m.phone)
	m.subItems = nil
	m.subKeys = nil
	m.subAbouts = nil
	m.subBadges = nil
	for _, k := range keys {
		m.subItems = append(m.subItems, scan.Systems[k])
		m.subKeys = append(m.subKeys, k)
		m.subAbouts = append(m.subAbouts, fmt.Sprintf("Tell the installer the phone currently runs %s (saved to workshop/phone-system.json).", scan.Systems[k]))
		m.subBadges = append(m.subBadges, "SAFE")
	}
	m.subItems = append(m.subItems, "I don't know")
	m.subKeys = append(m.subKeys, "")
	m.subAbouts = append(m.subAbouts, "Continue without tagging modes as recommended or not suitable.")
	m.subBadges = append(m.subBadges, "WIP")
	m.subCursor = 0
	m.screen = screenInstallSystem
}

func (m *Model) openInstallModePicker() {
	d := m.currentDistro()
	m.subTitle = fmt.Sprintf("%s: choose install mode", d.Name)
	shown := m.phone
	shown.System = m.installSystem
	m.subNote = scan.Describe(shown)
	m.subItems = nil
	m.subAbouts = nil
	m.subBadges = nil
	m.subKeys = nil
	recIdx := 0
	foundRec := false
	for i, mode := range d.Modes {
		f := scan.Fit(mode, m.installSystem)
		m.subItems = append(m.subItems, mode.Name)
		about := mode.About
		if f == "recommended" {
			about += "  Recommended for the system on your phone."
		} else if f == "not suitable" {
			about += "  Not suitable: this phone's startup files are Android's, so it would not start."
		}
		if mode.NeedsSlot {
			about += "  Needs slot a to be the active slot."
		}
		m.subAbouts = append(m.subAbouts, about)
		badge := "WRITES PHONE"
		if f == "recommended" {
			badge = "RECOMMENDED"
			if !foundRec {
				recIdx = i
				foundRec = true
			}
		} else if f == "not suitable" {
			badge = "NOT SUITABLE"
		}
		m.subBadges = append(m.subBadges, badge)
		m.subKeys = append(m.subKeys, f)
	}
	m.subCursor = recIdx
	m.screen = screenInstallMode
}

func (m *Model) openInstallHow() {
	m.subTitle = m.installMode.Name
	m.subNote = m.installMode.About
	m.subItems = []string{
		"Dry run: show every command, write nothing",
		"Do it: write to the phone (streams live; each script asks for YES)",
	}
	m.subAbouts = []string{
		"Runs with DRY_RUN=1 inside the TUI. Prints every fastboot/flash command and writes a full log without touching the phone.",
		"Verifies model k6886v1_64, lock state, battery, and image SHA-256, then streams fastboot chunk progress with an in-TUI YES confirmation modal.",
	}
	m.subBadges = []string{"SAFE", "WRITES PHONE"}
	m.subCursor = 0
	m.screen = screenInstallHow
}

func (m *Model) openSetupForm() {
	d := m.currentDistro()
	if d.Build == "" {
		m.openViewer(d.Name+": Set password and SSH", []string{
			"There is no image builder for this distro yet.",
			"Nothing would use these settings until a build script exists.",
		})
		return
	}
	m.setupDiscKeys = setup.DiscoverPublicKeys()
	m.setupKeyIdx = -1
	m.setupSSH = m.settings.SSH != "off"
	m.setupPass.SetValue("")
	m.setupConfirm.SetValue("")
	m.setupKeyInput.SetValue("")
	if len(m.setupDiscKeys) > 0 {
		m.setupKeyInput.Placeholder = fmt.Sprintf("Tab cycles discovered keys (%d found) or type path", len(m.setupDiscKeys))
	}
	m.setupErr = ""
	m.setupFocus = 2
	m.updateSetupFocus()
	m.screen = screenSetupForm
}

func (m *Model) updateSetupFocus() {
	m.setupPass.Blur()
	m.setupConfirm.Blur()
	m.setupKeyInput.Blur()
	switch m.setupFocus {
	case 2:
		m.setupPass.Focus()
	case 3:
		m.setupConfirm.Focus()
	case 4:
		m.setupKeyInput.Focus()
	}
}

func (m *Model) openLogPicker() {
	m.logFiles = flash.ListLogs(m.workRoot)
	if len(m.logFiles) == 0 {
		m.openViewer("Installer Logs", []string{
			fmt.Sprintf("No installer logs found in %s yet.", filepath.Join(m.workRoot, "logs")),
		})
		return
	}
	m.subTitle = "Installer Logs (newest first)"
	m.subNote = filepath.Join(m.workRoot, "logs")
	m.subItems = nil
	m.subAbouts = nil
	m.subBadges = nil
	for _, p := range m.logFiles {
		m.subItems = append(m.subItems, filepath.Base(p))
		info, err := os.Stat(p)
		sz := ""
		if err == nil {
			sz = fmt.Sprintf("Size: %d bytes · Modified: %s", info.Size(), info.ModTime().Format("2006-01-02 15:04:05"))
		}
		m.subAbouts = append(m.subAbouts, sz+" — Press Enter to inspect in scrollable viewer.")
		m.subBadges = append(m.subBadges, "SAFE")
	}
	m.subCursor = 0
	m.screen = screenLogPicker
}

// Update handles every Bubble Tea message and keypress.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		rightW := max(30, m.width-66)
		m.prog.Width = max(20, rightW-10)
		m.vp.Width = max(40, m.width-8)
		m.vp.Height = max(8, m.height-10)
		return m, nil

	case glyphTickMsg:
		m.glyphFrame = (m.glyphFrame + 1) % 4
		if m.anim {
			return m, glyphTickCmd()
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case progress.FrameMsg:
		pm, cmd := m.prog.Update(msg)
		m.prog = pm.(progress.Model)
		return m, cmd

	case scanDoneMsg:
		m.phone = msg.res
		m.scanOK = true
		m.appendLog(scan.Describe(msg.res))
		return m, nil

	case checkDoneMsg:
		m.busy = false
		m.doneKeys[msg.key] = true
		m.taskLabel = "✓ " + msg.title
		for _, l := range msg.lines {
			if strings.TrimSpace(l) != "" {
				m.appendLog("  " + l)
			}
		}
		m.openViewer(m.currentDistro().Name+": "+msg.title, msg.lines)
		return m, m.prog.SetPercent(1.0)

	case ptyPromptMsg:
		m.yesPromptText = msg.prompt
		m.yesReplyCh = msg.replyCh
		m.yesInput.SetValue("")
		m.yesInput.Focus()
		m.screen = screenConfirmYES
		return m, nil

	case progressUpdateMsg:
		if msg.label != "" {
			m.taskLabel = msg.label
		}
		if msg.logLine != "" {
			m.appendLog("  " + msg.logLine)
		}
		if msg.rescue {
			m.rescueAlert = "RESCUE SHELL DETECTED — press 'x' to open telnet 192.168.2.15"
		}
		var cmds []tea.Cmd
		if msg.hasPercent {
			cmds = append(cmds, m.prog.SetPercent(msg.percent))
		}
		if m.progressCh != nil {
			cmds = append(cmds, waitProgressMsg(m.progressCh))
		}
		return m, tea.Batch(cmds...)

	case taskFinishedMsg:
		m.busy = false
		m.progressCh = nil
		m.taskCancel = nil
		m.doneKeys[msg.key] = true
		m.taskLabel = "✓ " + msg.title
		if msg.askReboot {
			m.postFlashLog = msg.logPath
			m.screen = screenPostFlashReboot
		} else if msg.openLog {
			m.openViewer(msg.title, msg.lines)
		}
		cmds := []tea.Cmd{m.prog.SetPercent(1.0)}
		if msg.rescan {
			cmds = append(cmds, m.scanCmd())
		}
		return m, tea.Batch(cmds...)

	case execFinishedMsg:
		m.busy = false
		if msg.continueRealExec {
			if !msg.bootReady {
				m.openViewer("Install cancelled", []string{"Nothing was written: the phone is not in the bootloader."})
				return m, m.scanCmd()
			}
			return m, m.startStreamInstall(false)
		}
		m.doneKeys[msg.key] = true
		m.taskLabel = "✓ " + msg.title
		for _, l := range msg.lines {
			m.appendLog("  " + l)
		}
		m.openViewer(msg.title, msg.lines)
		if msg.rescan {
			return m, m.scanCmd()
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if k == "ctrl+c" {
		if m.taskCancel != nil {
			m.taskCancel()
		}
		return m, tea.Quit
	}

	switch m.screen {
	case screenConfirmYES:
		switch k {
		case "esc":
			if m.taskCancel != nil {
				m.taskCancel()
			}
			if m.yesReplyCh != nil {
				m.yesReplyCh <- "NO"
				m.yesReplyCh = nil
			}
			m.yesInput.Blur()
			m.screen = screenMain
			return m, waitProgressMsg(m.progressCh)
		case "enter":
			ans := strings.TrimSpace(m.yesInput.Value())
			if m.yesReplyCh != nil {
				m.yesReplyCh <- ans
				m.yesReplyCh = nil
			}
			m.yesInput.Blur()
			m.screen = screenMain
			return m, waitProgressMsg(m.progressCh)
		}
		var cmd tea.Cmd
		m.yesInput, cmd = m.yesInput.Update(msg)
		return m, cmd

	case screenPostFlashReboot:
		switch strings.ToLower(k) {
		case "y", "enter":
			m.screen = screenMain
			_ = exec.Command("fastboot", "reboot").Run()
			m.appendLog("Rebooting phone via fastboot reboot — starting first-boot watcher...")
			return m, m.startWatch()
		case "n", "esc", "q":
			m.openViewer("Flash complete", []string{
				"Written. Restart when ready with: fastboot reboot",
				"Log: " + m.postFlashLog,
			})
			return m, nil
		}
		return m, nil

	case screenHelp, screenUnlockGuide:
		if k == "esc" || k == "q" || k == "?" || k == "u" || k == "enter" {
			m.screen = screenMain
		}
		return m, nil

	case screenViewer:
		switch k {
		case "esc", "q", "left":
			m.screen = screenMain
			return m, nil
		case "g", "home":
			m.vp.GotoTop()
			return m, nil
		case "G", "end":
			m.vp.GotoBottom()
			return m, nil
		}
		var cmd tea.Cmd
		m.vp, cmd = m.vp.Update(msg)
		return m, cmd

	case screenSetupForm:
		return m.handleSetupFormKey(msg)

	case screenScanFix, screenInstallSystem, screenInstallMode, screenInstallHow, screenLogPicker, screenRescueMenu:
		return m.handleSubMenuKey(k)
	}

	// Main screen keys
	if m.busy {
		if k == "esc" && m.taskCancel != nil {
			m.taskCancel()
			m.taskLabel = "Cancelling active task..."
		}
		if k == "q" {
			if m.taskCancel != nil {
				m.taskCancel()
			}
			return m, tea.Quit
		}
		return m, nil
	}

	switch k {
	case "q":
		return m, tea.Quit
	case "up", "k":
		m.cursor = (m.cursor - 1 + len(Actions)) % len(Actions)
	case "down", "j":
		m.cursor = (m.cursor + 1) % len(Actions)
	case "[":
		if len(m.distros) > 0 {
			m.distroIdx = (m.distroIdx - 1 + len(m.distros)) % len(m.distros)
		}
	case "]":
		if len(m.distros) > 0 {
			m.distroIdx = (m.distroIdx + 1) % len(m.distros)
		}
	case "t":
		m.themeIdx = (m.themeIdx + 1) % len(themes)
		th := m.theme()
		m.anim = !th.ASCIIOnly
		m.prog = newProgressBar(th, max(20, m.width-76))
		if !th.ASCIIOnly {
			m.spin.Style = lipgloss.NewStyle().Foreground(th.Info)
		}
	case "r":
		m.taskLabel = "Rescanning connected phone..."
		return m, m.scanCmd()
	case "l":
		m.openLogPicker()
	case "f":
		return m, m.startFetchFiles()
	case "u":
		m.screen = screenUnlockGuide
	case "x":
		m.openRescueMenu()
	case "?":
		m.screen = screenHelp
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		m.cursor = int(k[0] - '1')
	case "0":
		if len(Actions) >= 10 {
			m.cursor = 9
		}
	case "enter":
		return m.activateAction(Actions[m.cursor])
	}
	return m, nil
}

func (m Model) handleSubMenuKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc", "q", "left":
		if m.screen == screenInstallHow {
			m.openInstallModePicker()
		} else {
			m.screen = screenMain
		}
		return m, nil
	case "up", "k":
		if len(m.subItems) > 0 {
			m.subCursor = (m.subCursor - 1 + len(m.subItems)) % len(m.subItems)
		}
		return m, nil
	case "down", "j":
		if len(m.subItems) > 0 {
			m.subCursor = (m.subCursor + 1) % len(m.subItems)
		}
		return m, nil
	case "enter":
		switch m.screen {
		case screenScanFix:
			if m.subCursor > 0 && m.subCursor < len(m.subKeys) {
				sys := m.subKeys[m.subCursor]
				_ = scan.Remember(sys, m.workRoot)
				m.phone.System = sys
				m.phone.Seen = ""
				m.appendLog("Remembered system: " + scan.Systems[sys])
			}
			m.doneKeys["scan"] = true
			m.screen = screenMain
			return m, nil

		case screenRescueMenu:
			choice := m.subKeys[m.subCursor]
			switch choice {
			case "telnet":
				m.screen = screenMain
				m.execLines = nil
				cmd := newRescueTelnetExec(&m.execLines)
				return m, tea.Exec(cmd, func(err error) tea.Msg {
					return execFinishedMsg{key: "rescue", title: "Rescue Telnet", lines: m.execLines, rescan: true}
				})
			case "crash":
				m.screen = screenMain
				m.busy = true
				m.taskLabel = "Pulling scrubbed crash logs over SSH..."
				root := m.workRoot
				return m, func() tea.Msg {
					_, lines, err := rescue.PullCrashLogs(root)
					if err != nil {
						return checkDoneMsg{title: "Crash logs", lines: []string{err.Error()}, key: "rescue"}
					}
					return checkDoneMsg{title: "Crash & boot logs (scrubbed)", lines: lines, key: "rescue"}
				}
			case "report":
				m.screen = screenMain
				_, lines, err := rescue.ExportBugReport(m.repo, m.workRoot)
				if err != nil {
					m.openViewer("Bug Report Error", []string{err.Error()})
				} else {
					m.appendLog(lines[0])
					m.openViewer("Scrubbed Bug Report", lines)
				}
				return m, nil
			case "verify-backup":
				m.screen = screenMain
				backups := backup.ListBackups(m.workRoot)
				if len(backups) == 0 {
					m.openViewer("Partition Backups", []string{"No backups with SHA256SUMS found under " + filepath.Join(m.workRoot, "backup")})
					return m, nil
				}
				m.busy = true
				m.taskLabel = "Verifying backup " + backups[0].Name + "..."
				dir := backups[0].Path
				return m, func() tea.Msg {
					res := backup.VerifyBackup(dir, nil)
					return checkDoneMsg{title: "Backup verification", lines: res.Lines, key: "rescue"}
				}
			case "backup-dry":
				m.screen = screenMain
				cmd, env := backup.BackupCommand(m.repo, m.workRoot, true, false)
				ctx, cancel := context.WithCancel(context.Background())
				m.taskCancel = cancel
				m.busy = true
				m.taskLabel = "Partition backup Dry Run (05-backup-partitions.sh)..."
				ch := make(chan tea.Msg, 64)
				m.progressCh = ch
				root := m.workRoot
				go func() {
					defer close(ch)
					logPath, _ := flash.NewLog("backup-dry", root)
					var lines []string
					code := stream.RunPTY(ctx, [][]string{cmd}, env, "DRY_RUN=1 ", logPath, func(ev stream.Event) {
						if ev.Line != "" {
							lines = append(lines, ev.Line)
							ch <- progressUpdateMsg{logLine: ev.Line}
						}
					})
					head := fmt.Sprintf("Backup dry run finished (exit %d). Log: %s", code, logPath)
					ch <- taskFinishedMsg{key: "rescue", title: "Partition backup (Dry Run)", lines: append([]string{head, ""}, lines...), openLog: true}
				}()
				return m, tea.Batch(m.prog.SetPercent(0), waitProgressMsg(ch))
			case "repair":
				d := m.currentDistro()
				for _, mode := range d.Modes {
					if strings.Contains(strings.ToLower(mode.Name), "repair") {
						m.installSystem = m.phone.System
						m.installMode = mode
						m.installFit = scan.Fit(mode, m.installSystem)
						m.openInstallHow()
						return m, nil
					}
				}
				m.openViewer("Repair Startup Files", []string{"No repair mode is defined for " + d.Name + " yet. Switch to Droidian with [ / ]."})
				return m, nil
			}

		case screenInstallSystem:
			if m.subCursor < len(m.subKeys) && m.subKeys[m.subCursor] != "" {
				m.installSystem = m.subKeys[m.subCursor]
				_ = scan.Remember(m.installSystem, m.workRoot)
				m.phone.System = m.installSystem
			} else {
				m.installSystem = ""
			}
			m.openInstallModePicker()
			return m, nil

		case screenInstallMode:
			d := m.currentDistro()
			if m.subCursor < len(d.Modes) {
				m.installMode = d.Modes[m.subCursor]
				m.installFit = m.subKeys[m.subCursor]
				m.openInstallHow()
			}
			return m, nil

		case screenInstallHow:
			dry := m.subCursor == 0
			if !dry && m.installFit == "not suitable" {
				m.openViewer("Install blocked — mode not suitable", []string{
					fmt.Sprintf("Not done. This does not fit %s:", scan.Systems[m.installSystem]),
					"its startup files are Android's, so the phone would not start.",
					"Choose the mode marked [RECOMMENDED].",
					"",
					"If that system is wrong, choose 'Scan the phone'.",
				})
				return m, nil
			}
			m.screen = screenMain
			if dry || m.phone.Mode == "bootloader" {
				return m, m.startStreamInstall(dry)
			}
			// Phone not in bootloader yet: hand off TTY to phone.ToBootloader first, then stream flash.
			m.execLines = nil
			m.execBootReady = false
			cmd := newPhoneModeExec(m.workRoot, m.installSystem, &m.execBootReady, &m.execLines)
			return m, tea.Exec(cmd, func(err error) tea.Msg {
				return execFinishedMsg{
					key:              "install",
					title:            "Bootloader check",
					lines:            m.execLines,
					continueRealExec: true,
					bootReady:        m.execBootReady,
				}
			})

		case screenLogPicker:
			if m.subCursor < len(m.logFiles) {
				p := m.logFiles[m.subCursor]
				raw, err := os.ReadFile(p)
				if err != nil {
					m.openViewer(filepath.Base(p), []string{fmt.Sprintf("Read error: %v", err)})
				} else {
					m.openViewer(filepath.Base(p), strings.Split(string(raw), "\n"))
				}
			}
			return m, nil
		}
	}
	return m, nil
}

func (m Model) handleSetupFormKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	switch k {
	case "esc":
		m.screen = screenMain
		return m, nil
	case "up", "shift+tab":
		m.setupFocus = (m.setupFocus - 1 + 6) % 6
		m.updateSetupFocus()
		return m, nil
	case "down":
		m.setupFocus = (m.setupFocus + 1) % 6
		m.updateSetupFocus()
		return m, nil
	case "tab":
		if m.setupFocus == 4 && len(m.setupDiscKeys) > 0 {
			m.setupKeyIdx = (m.setupKeyIdx + 1) % (len(m.setupDiscKeys) + 1)
			if m.setupKeyIdx < len(m.setupDiscKeys) {
				m.setupKeyInput.SetValue(m.setupDiscKeys[m.setupKeyIdx])
			} else {
				m.setupKeyInput.SetValue("")
			}
			return m, nil
		}
		m.setupFocus = (m.setupFocus + 1) % 6
		m.updateSetupFocus()
		return m, nil
	case " ":
		if m.setupFocus == 0 {
			m.setupSSH = !m.setupSSH
			return m, nil
		}
		if m.setupFocus == 1 {
			m.setupSizeIdx = (m.setupSizeIdx + 1) % len(setup.AllowedRootfsSizes)
			return m, nil
		}
	case "enter":
		if m.setupFocus == 0 {
			m.setupSSH = !m.setupSSH
			return m, nil
		}
		if m.setupFocus == 1 {
			m.setupSizeIdx = (m.setupSizeIdx + 1) % len(setup.AllowedRootfsSizes)
			return m, nil
		}
		if m.setupFocus < 5 {
			m.setupFocus++
			m.updateSetupFocus()
			return m, nil
		}
		st, notes, err := setup.Configure(
			m.workRoot,
			m.setupSSH,
			m.setupPass.Value(),
			m.setupConfirm.Value(),
			m.setupKeyInput.Value(),
			setup.AllowedRootfsSizes[m.setupSizeIdx],
		)
		if err != nil {
			m.setupErr = err.Error()
			return m, nil
		}
		m.settings = st
		m.doneKeys["setup"] = true
		m.taskLabel = "✓ Session password & SSH configured"
		for _, n := range notes {
			m.appendLog("  " + n)
		}
		m.openViewer("Set password and SSH", notes)
		return m, nil
	}

	var cmd tea.Cmd
	switch m.setupFocus {
	case 2:
		m.setupPass, cmd = m.setupPass.Update(msg)
	case 3:
		m.setupConfirm, cmd = m.setupConfirm.Update(msg)
	case 4:
		m.setupKeyInput, cmd = m.setupKeyInput.Update(msg)
	}
	return m, cmd
}

func (m Model) activateAction(a Action) (tea.Model, tea.Cmd) {
	d := m.currentDistro()
	switch a.Key {
	case "check":
		return m, m.startCheckComputer()
	case "scan":
		m.openScanFix()
		return m, m.scanCmd()
	case "mode":
		m.execLines = nil
		cmd := newPhoneModeExec(m.workRoot, m.phone.System, nil, &m.execLines)
		return m, tea.Exec(cmd, func(err error) tea.Msg {
			return execFinishedMsg{key: "mode", title: "Get the phone ready", lines: m.execLines, rescan: true}
		})
	case "files":
		return m, m.startVerifyFiles()
	case "plan":
		m.doneKeys["plan"] = true
		m.openViewer(d.Name+": Install plan", core.Plan(d))
		return m, nil
	case "setup":
		m.openSetupForm()
		return m, nil
	case "build":
		return m, m.startStreamBuild()
	case "install":
		m.openInstallFlow()
		return m, nil
	case "watch":
		return m, m.startWatch()
	case "grow":
		if d.Image == "" {
			m.openViewer(d.Name+": Grow storage", []string{"This is only set up for Droidian."})
			return m, nil
		}
		m.execLines = nil
		cmd := newGrowExec(m.repo, m.workRoot, &m.execLines)
		return m, tea.Exec(cmd, func(err error) tea.Msg {
			return execFinishedMsg{key: "grow", title: d.Name + ": Grow system storage", lines: m.execLines}
		})
	}
	return m, nil
}

// View renders the active screen.
func (m Model) View() string {
	th := m.theme()
	w := max(96, m.width-4)

	switch m.screen {
	case screenHelp:
		return m.renderHelpModal(th, w)
	case screenUnlockGuide:
		return m.renderUnlockGuideModal(th, w)
	case screenConfirmYES:
		return m.renderConfirmYES(th, w)
	case screenPostFlashReboot:
		return m.renderPostFlashReboot(th, w)
	case screenViewer:
		return m.renderViewer(th, w)
	case screenSetupForm:
		return m.renderSetupForm(th, w)
	case screenScanFix, screenInstallSystem, screenInstallMode, screenInstallHow, screenLogPicker, screenRescueMenu:
		return m.renderSubMenu(th, w)
	default:
		return m.renderMain(th, w)
	}
}

func (m Model) renderBanner(th Theme, w int) string {
	d := m.currentDistro()
	built, total := core.BuiltCount(d)
	dot := lipgloss.NewStyle().Foreground(th.Accent).Bold(true).Render("●")
	if th.ASCIIOnly {
		dot = "*"
	}
	titleLine := fmt.Sprintf("%s %s  %s",
		dot,
		lipgloss.NewStyle().Bold(true).Render("NOTHING PHONE (2a) // INSTALLER"),
		lipgloss.NewStyle().Foreground(th.Subtext).Render(th.Name),
	)
	subLine := fmt.Sprintf("%s %s",
		lipgloss.NewStyle().Foreground(th.Info).Bold(true).Render(d.Name),
		lipgloss.NewStyle().Foreground(th.Subtext).Render(fmt.Sprintf("— %s (%d/%d built)", d.About, built, total)),
	)

	pillColor := th.Dim
	pillDot := "○"
	switch m.phone.Mode {
	case "bootloader":
		pillColor, pillDot = th.Success, "●"
	case "android", "linux", "recovery", "fastbootd":
		pillColor, pillDot = th.Warn, "●"
	case "rescue", "several":
		pillColor, pillDot = th.Danger, "●"
	}
	sysShort := "system: unknown"
	if label, ok := scan.Systems[m.phone.System]; ok {
		sysShort = label
	}
	pill := lipgloss.NewStyle().Align(lipgloss.Right).Width(32).Render(
		lipgloss.NewStyle().Foreground(pillColor).Bold(true).Render(fmt.Sprintf("%s %s", pillDot, strings.ToUpper(m.phone.Mode))) + "\n" +
			lipgloss.NewStyle().Foreground(th.Subtext).Render(sysShort),
	)
	titleCol := lipgloss.NewStyle().Padding(0, 2).Width(max(30, w-48)).Render(titleLine + "\n" + subLine)
	return lipgloss.NewStyle().
		Border(th.boxBorder()).
		BorderForeground(th.Border).
		Padding(0, 1).
		Width(w).
		Render(lipgloss.JoinHorizontal(lipgloss.Center, m.theme().renderGlyph(m.glyphFrame, m.busy, m.anim), titleCol, pill))
}

func (m Model) renderMain(th Theme, w int) string {
	d := m.currentDistro()
	banner := m.renderBanner(th, w)

	pwStyle := th.Warn
	if m.settings.Configured {
		pwStyle = th.Success
	}
	imgBuilt := flash.ImageBuilt(d, m.workRoot)
	imgText, imgColor := "not built yet", th.Subtext
	if imgBuilt {
		imgText, imgColor = "built (on disk)", th.Success
	}
	_, nextHint := NextRecommendedStep(d, m.settings, m.phone.Mode, imgBuilt)
	strip := lipgloss.NewStyle().Padding(0, 2).Render(fmt.Sprintf(
		"Distro [%d/%d] ([ / ])  │  Pass: %s  │  Img: %s  │  Next: %s",
		m.distroIdx+1, len(m.distros),
		lipgloss.NewStyle().Foreground(pwStyle).Render(m.settings.Summary()),
		lipgloss.NewStyle().Foreground(imgColor).Render(imgText),
		lipgloss.NewStyle().Foreground(th.Info).Bold(true).Render(nextHint),
	))

	leftW := 60
	var rows []string
	rows = append(rows, lipgloss.NewStyle().Bold(true).Render("WORKFLOW STEPS")+
		lipgloss.NewStyle().Foreground(th.Subtext).Render("  (↑/↓ · 1-9/0 · Enter)"))
	rows = append(rows, "")
	for i, a := range Actions {
		avail := a.Available(d)
		badge := a.Badge
		if !avail {
			badge = "N/A"
		}
		mark := "  "
		if m.doneKeys[a.Key] {
			mark = lipgloss.NewStyle().Foreground(th.Success).Render("✓ ")
		}
		label := fmt.Sprintf("%s. %-36s", a.Hotkey, a.Name)
		if !avail {
			label = lipgloss.NewStyle().Foreground(th.Dim).Render(label)
		} else if i == m.cursor {
			label = lipgloss.NewStyle().Bold(true).Render(label)
		}
		line := fmt.Sprintf("%s%s %s", mark, label, th.badgeStyle(badge).Render("["+badge+"]"))
		if i == m.cursor {
			if th.ASCIIOnly {
				line = "> " + strings.TrimPrefix(line, "  ")
			} else {
				line = lipgloss.NewStyle().Background(th.Highlight).Width(leftW - 4).Render(line)
			}
		}
		rows = append(rows, line)
	}
	bodyH := max(17, m.height-11)
	leftPane := lipgloss.NewStyle().
		Border(th.boxBorder()).
		BorderForeground(th.Border).
		Padding(0, 1).
		Width(leftW).
		Height(bodyH).
		Render(strings.Join(rows, "\n"))

	rightW := max(36, w-leftW-2)
	cur := Actions[m.cursor]
	hintText := strings.Join([]string{
		lipgloss.NewStyle().Foreground(th.Accent).Bold(true).Render("▸ ") +
			lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("STEP %d: %s", cur.Num, strings.ToUpper(cur.Name))),
		"",
		lipgloss.NewStyle().Bold(true).Render("What it does: ") + cur.What,
		lipgloss.NewStyle().Bold(true).Render("Safety:       ") + cur.Safety,
		lipgloss.NewStyle().Bold(true).Render("Tip:          ") + cur.DynamicTip(d, m.settings, m.workRoot),
	}, "\n")
	hintCard := lipgloss.NewStyle().
		Border(th.boxBorder()).
		BorderForeground(th.Border).
		Padding(0, 1).
		Width(rightW).
		Render(hintText)

	spinPrefix := ""
	if m.busy {
		spinPrefix = m.spin.View() + " "
	}
	actLines := []string{
		lipgloss.NewStyle().Bold(true).Render(spinPrefix + m.taskLabel),
		m.prog.View(),
	}
	if m.rescueAlert != "" {
		actLines = append(actLines, lipgloss.NewStyle().Foreground(th.Danger).Bold(true).Render("⚠ "+m.rescueAlert))
	}
	actLines = append(actLines, "")
	visibleLogs := m.logs
	maxLogs := max(4, bodyH-lipgloss.Height(hintCard)-6)
	if len(visibleLogs) > maxLogs {
		visibleLogs = visibleLogs[len(visibleLogs)-maxLogs:]
	}
	actLines = append(actLines, lipgloss.NewStyle().Foreground(th.Subtext).Render(strings.Join(visibleLogs, "\n")))

	actCard := lipgloss.NewStyle().
		Border(th.boxBorder()).
		BorderForeground(th.Border).
		Padding(0, 1).
		Width(rightW).
		Height(max(7, bodyH-lipgloss.Height(hintCard))).
		Render(strings.Join(actLines, "\n"))

	rightPane := lipgloss.JoinVertical(lipgloss.Left, hintCard, actCard)
	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane)
	footer := lipgloss.NewStyle().Foreground(th.Subtext).Padding(0, 2).Render(
		"q quit  ·  t theme  ·  [ / ] distro  ·  r rescan  ·  f fetch  ·  u unlock  ·  l logs  ·  x rescue  ·  ? help",
	)
	return lipgloss.JoinVertical(lipgloss.Left, banner, strip, body, footer)
}

func (m Model) renderConfirmYES(th Theme, w int) string {
	box := lipgloss.NewStyle().
		Border(th.modalBorder()).
		BorderForeground(th.Danger).
		Padding(1, 2).
		Width(min(80, w)).
		Render(
			lipgloss.NewStyle().Foreground(th.Danger).Bold(true).Render("⚠ CONFIRM WRITE TO PHONE") + "\n\n" +
				m.yesPromptText + "\n\n" +
				m.yesInput.View() + "\n\n" +
				lipgloss.NewStyle().Foreground(th.Subtext).Render("Type YES and press Enter to proceed · Any other input or Esc aborts safely."),
		)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) renderPostFlashReboot(th Theme, w int) string {
	box := lipgloss.NewStyle().
		Border(th.modalBorder()).
		BorderForeground(th.Success).
		Padding(1, 2).
		Width(min(74, w)).
		Render(
			lipgloss.NewStyle().Foreground(th.Success).Bold(true).Render("✓ FLASH COMPLETE") + "\n\n" +
				"Log saved to: " + m.postFlashLog + "\n\n" +
				lipgloss.NewStyle().Bold(true).Render("Restart the phone now and watch its first start? [Y/n]") + "\n\n" +
				lipgloss.NewStyle().Foreground(th.Subtext).Render("Press Y / Enter to run fastboot reboot & watch · Press N / Esc to stay in bootloader."),
		)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) renderSubMenu(th Theme, w int) string {
	banner := m.renderBanner(th, w)
	var rows []string
	rows = append(rows, lipgloss.NewStyle().Bold(true).Render(m.subTitle))
	if m.subNote != "" {
		rows = append(rows, lipgloss.NewStyle().Foreground(th.Subtext).Render(m.subNote))
	}
	rows = append(rows, "")
	for i, item := range m.subItems {
		badge := ""
		if i < len(m.subBadges) && m.subBadges[i] != "" {
			badge = "  " + th.badgeStyle(m.subBadges[i]).Render("["+m.subBadges[i]+"]")
		}
		line := "  " + item + badge
		if i == m.subCursor {
			if th.ASCIIOnly {
				line = "> " + item + badge
			} else {
				line = lipgloss.NewStyle().Background(th.Highlight).Bold(true).Width(w - 6).Render(line)
			}
		}
		rows = append(rows, line)
	}
	listBox := lipgloss.NewStyle().
		Border(th.boxBorder()).
		BorderForeground(th.Border).
		Padding(1, 2).
		Width(w).
		Render(strings.Join(rows, "\n"))

	about := ""
	if m.subCursor < len(m.subAbouts) {
		about = m.subAbouts[m.subCursor]
	}
	hintBox := lipgloss.NewStyle().
		Border(th.boxBorder()).
		BorderForeground(th.Accent).
		Padding(0, 2).
		Width(w).
		Render(lipgloss.NewStyle().Bold(true).Render("Details & Hint: ") + about)

	footer := lipgloss.NewStyle().Foreground(th.Subtext).Padding(0, 2).Render("↑/↓ move  ·  Enter select  ·  Esc / q back")
	return lipgloss.JoinVertical(lipgloss.Left, banner, listBox, hintBox, footer)
}

func (m Model) renderSetupForm(th Theme, w int) string {
	banner := m.renderBanner(th, w)
	sshVal := "[x] ON"
	if !m.setupSSH {
		sshVal = "[ ] OFF"
	}
	mark := func(idx int) string {
		if m.setupFocus == idx {
			return lipgloss.NewStyle().Foreground(th.Accent).Bold(true).Render("▸ ")
		}
		return "  "
	}
	warnLine := ""
	if pw := m.setupPass.Value(); len(pw) > 0 && len(pw) < setup.MinSSHPasswordLen {
		warnLine = lipgloss.NewStyle().Foreground(th.Warn).Render("  ⚠ Shorter than 6 chars: SSH will accept keys only (no password SSH login).")
	}
	errLine := ""
	if m.setupErr != "" {
		errLine = lipgloss.NewStyle().Foreground(th.Danger).Bold(true).Render("  ✗ " + m.setupErr)
	}
	saveBtn := "[ Save settings for next build ]"
	if m.setupFocus == 5 {
		saveBtn = lipgloss.NewStyle().Background(th.Accent).Foreground(lipgloss.Color("#ffffff")).Bold(true).Render(" " + saveBtn + " ")
	}
	sizeGB := setup.AllowedRootfsSizes[m.setupSizeIdx]
	lines := []string{
		lipgloss.NewStyle().Bold(true).Render("SESSION BUILD SETTINGS (Step 6)"),
		lipgloss.NewStyle().Foreground(th.Subtext).Render(fmt.Sprintf("Current: %s · Stored in memory until Step 7 builds userdata.sparse.img.", m.settings.Summary())),
		lipgloss.NewStyle().Foreground(th.Subtext).Render("Rule: digits are easiest on the phone lock screen; passwords < 6 chars force SSH key-only login."),
		"",
		fmt.Sprintf("%sSSH server on phone (Space/Enter toggle): %s", mark(0), lipgloss.NewStyle().Bold(true).Render(sshVal)),
		fmt.Sprintf("%sSystem image size (Space/Enter cycle):    %s", mark(1), lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("%d GB (outer image: %d GB)", sizeGB, sizeGB+4))),
		fmt.Sprintf("%sNew password:      %s", mark(2), m.setupPass.View()),
		fmt.Sprintf("%sConfirm password:  %s", mark(3), m.setupConfirm.View()),
	}
	if warnLine != "" {
		lines = append(lines, warnLine)
	}
	lines = append(lines,
		fmt.Sprintf("%sExtra SSH .pub key: %s", mark(4), m.setupKeyInput.View()),
		lipgloss.NewStyle().Foreground(th.Subtext).Render(fmt.Sprintf("  (Installer key %s.pub is always included automatically; Tab cycles ~/.ssh/*.pub)", firstboot.KeyPath(m.workRoot))),
		"",
		mark(5)+saveBtn,
	)
	if errLine != "" {
		lines = append(lines, "", errLine)
	}
	form := lipgloss.NewStyle().
		Border(th.boxBorder()).
		BorderForeground(th.Border).
		Padding(1, 2).
		Width(w).
		Render(strings.Join(lines, "\n"))
	footer := lipgloss.NewStyle().Foreground(th.Subtext).Padding(0, 2).Render("↑/↓ or Tab move  ·  Space toggle SSH  ·  Enter next/save  ·  Esc cancel")
	return lipgloss.JoinVertical(lipgloss.Left, banner, form, footer)
}

func (m Model) renderViewer(th Theme, w int) string {
	pct := int(m.vp.ScrollPercent() * 100)
	head := lipgloss.NewStyle().
		Border(th.boxBorder()).
		BorderForeground(th.Border).
		Padding(0, 2).
		Width(w).
		Render(fmt.Sprintf("%s  %s",
			lipgloss.NewStyle().Bold(true).Render(m.viewerTitle),
			lipgloss.NewStyle().Foreground(th.Subtext).Render(fmt.Sprintf("(%d lines · %d%%)", len(m.viewerLines), pct)),
		))
	body := lipgloss.NewStyle().
		Border(th.boxBorder()).
		BorderForeground(th.Border).
		Padding(0, 1).
		Width(w).
		Render(m.vp.View())
	footer := lipgloss.NewStyle().Foreground(th.Subtext).Padding(0, 2).Render("↑/↓ scroll  ·  PgUp/PgDn page  ·  g/G top/bottom  ·  Esc / q back")
	return lipgloss.JoinVertical(lipgloss.Left, head, body, footer)
}

func (m Model) renderHelpModal(th Theme, w int) string {
	box := lipgloss.NewStyle().
		Border(th.modalBorder()).
		BorderForeground(th.Accent).
		Padding(1, 2).
		Width(min(82, w)).
		Render(
			lipgloss.NewStyle().Bold(true).Render("NOTHING PHONE (2a) // HARDWARE & SAFETY CHEAT SHEET") + "\n\n" +
				"Recommended First-Install Order:\n" +
				"  1. Check PC & phone  →  2. Scan phone       →  4. Check files\n" +
				"  6. Set password/SSH  →  7. Build image      →  3. Get to bootloader\n" +
				"  8. Install (Dry Run first!)  →  9. Watch    →  0. Grow storage\n\n" +
				"Hardware Button Combos (pacman / MT6886):\n" +
				"  • Bootloader mode : Power off, hold Volume Down + Power with USB connected\n" +
				"  • Stuck / looping : Hold Volume Down + Power until Fastboot stays (not Recovery)\n" +
				"  • Startup shell   : 'reboot bootloader' is ignored there — use Volume Down + Power\n" +
				"  • Rescue shell    : telnet 192.168.2.15 (or press 'x' for Rescue Tools)\n" +
				"  • Linux USB SSH   : ssh droidian@10.15.19.82\n\n" +
				"Hard Safety Guarantees:\n" +
				"  • Never writes preloader or lk\n" +
				"  • Verifies k6886v1_64, unlocked bootloader, battery, disk space & SHA-256\n" +
				"  • Defaults to Dry Run; real writes require typed YES at every script\n" +
				"  • Logs & scrubbed reports saved under: " + filepath.Join(m.workRoot, "logs") + "\n\n" +
				lipgloss.NewStyle().Foreground(th.Subtext).Render("Press Esc, Enter, q, or ? to close"),
		)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m *Model) startFetchFiles() tea.Cmd {
	d := m.currentDistro()
	ctx, cancel := context.WithCancel(context.Background())
	m.taskCancel = cancel
	m.busy = true
	m.rescueAlert = ""
	m.taskLabel = fmt.Sprintf("Fetching & verifying files for %s... (Esc to cancel)", d.Name)
	ch := make(chan tea.Msg, 64)
	m.progressCh = ch
	repo, root := m.repo, m.workRoot

	go func() {
		defer close(ch)
		sum, err := fetch.FetchDistro(ctx, d, fetch.Options{
			Repo:     repo,
			WorkRoot: root,
			OnProgress: func(p fetch.Progress) {
				pct := 0.0
				if p.Total > 0 {
					pct = float64(p.Done) / float64(p.Total)
				}
				overall := (float64(p.GroupIndex) + pct) / float64(max(1, p.GroupTotal))
				ch <- progressUpdateMsg{
					label:      fmt.Sprintf("FETCH [%d/%d] %s (%.1f MB/s)", p.GroupIndex+1, p.GroupTotal, p.File, p.MBPerSec),
					percent:    overall,
					hasPercent: true,
				}
			},
			OnLog: func(line string) {
				ch <- progressUpdateMsg{logLine: line}
			},
		})
		if ctx.Err() != nil {
			ch <- taskFinishedMsg{key: "files", title: d.Name + ": Fetch cancelled", lines: append(sum.Lines, "", "Download cancelled by user."), openLog: true}
			return
		}
		head := fmt.Sprintf("Done: %d downloaded, %d verified, %d manual.", sum.Downloaded, sum.Verified, sum.Manual)
		if err != nil {
			head = "Download stopped: " + err.Error()
		}
		ch <- taskFinishedMsg{
			key:     "files",
			title:   d.Name + ": Fetch & verify files",
			lines:   append([]string{head, ""}, sum.Lines...),
			openLog: true,
		}
	}()

	return tea.Batch(m.prog.SetPercent(0), waitProgressMsg(ch))
}

func (m Model) renderUnlockGuideModal(th Theme, w int) string {
	box := lipgloss.NewStyle().
		Border(th.modalBorder()).
		BorderForeground(th.Warn).
		Padding(1, 2).
		Width(min(82, w)).
		Render(
			lipgloss.NewStyle().Foreground(th.Warn).Bold(true).Render("NOTHING PHONE (2a) // BOOTLOADER UNLOCK GUIDE") + "\n\n" +
				"⚠ WARNING: Unlocking the bootloader ERASES ALL DATA on the phone.\n" +
				"  Copy your photos, messages, and app data off Android BEFORE unlocking.\n\n" +
				"Steps on Stock Nothing OS:\n" +
				"  1. Settings → About phone → tap Build number 7 times (enables Developer options).\n" +
				"  2. Settings → System → Developer options → turn ON 'OEM unlocking' and 'USB debugging'.\n" +
				"  3. Connect USB, run Step 3 (Get the phone ready) or power off & hold Volume Down + Power.\n" +
				"     (Note: 'reboot bootloader' is ignored from the Linux startup shell — use buttons.)\n" +
				"  4. On your computer, confirm product k6886v1_64, then run:\n" +
				"       fastboot flashing unlock\n" +
				"  5. Confirm unlock on the phone screen using Volume keys + Power.\n\n" +
				"After Unlocking:\n" +
				"  • NEVER relock the bootloader while Linux images are installed.\n" +
				"  • Once rooted or in Linux, back up nvram, nvdata, nvcfg, protect1, protect2 (IMEI/radio).\n\n" +
				lipgloss.NewStyle().Foreground(th.Subtext).Render("Press Esc, Enter, q, or u to close"),
		)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}
