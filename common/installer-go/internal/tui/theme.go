package tui

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Theme defines palette colors and border styles for the installer TUI.
type Theme struct {
	ID        string
	Name      string
	Border    lipgloss.Color
	Accent    lipgloss.Color
	Highlight lipgloss.Color
	Subtext   lipgloss.Color
	Success   lipgloss.Color
	Warn      lipgloss.Color
	Info      lipgloss.Color
	Danger    lipgloss.Color
	Dim       lipgloss.Color
	GradStart string
	GradEnd   string
	ASCIIOnly bool
}

var themes = []Theme{
	{
		ID: "nothing-dark", Name: "NOTHING DARK",
		Border: lipgloss.Color("#3f4454"), Accent: lipgloss.Color("#d71921"),
		Highlight: lipgloss.Color("#1f2433"), Subtext: lipgloss.Color("#9ca3af"),
		Success: lipgloss.Color("#22c55e"), Warn: lipgloss.Color("#eab308"),
		Info: lipgloss.Color("#38bdf8"), Danger: lipgloss.Color("#ef4444"),
		Dim: lipgloss.Color("#6b7280"), GradStart: "#2dd4bf", GradEnd: "#0ea5e9",
	},
	{
		ID: "niflheim-dusk", Name: "NIFLHEIM DUSK",
		Border: lipgloss.Color("#8b5cf6"), Accent: lipgloss.Color("#c4a7ff"),
		Highlight: lipgloss.Color("#2e1f4d"), Subtext: lipgloss.Color("#c4b5fd"),
		Success: lipgloss.Color("#34d399"), Warn: lipgloss.Color("#fbbf24"),
		Info: lipgloss.Color("#38bdf8"), Danger: lipgloss.Color("#fb7185"),
		Dim: lipgloss.Color("#7c6f9f"), GradStart: "#a855f7", GradEnd: "#38bdf8",
	},
	{
		ID: "high-contrast", Name: "HIGH CONTRAST",
		Border: lipgloss.Color("#ffffff"), Accent: lipgloss.Color("#ff2e2e"),
		Highlight: lipgloss.Color("#262626"), Subtext: lipgloss.Color("#d4d4d4"),
		Success: lipgloss.Color("#00ff66"), Warn: lipgloss.Color("#ffff00"),
		Info: lipgloss.Color("#00e5ff"), Danger: lipgloss.Color("#ff3333"),
		Dim: lipgloss.Color("#8a8a8a"), GradStart: "#00ff66", GradEnd: "#00e5ff",
	},
	{
		ID: "plain", Name: "PLAIN ASCII",
		Border: lipgloss.Color(""), Accent: lipgloss.Color(""),
		Highlight: lipgloss.Color(""), Subtext: lipgloss.Color(""),
		Success: lipgloss.Color(""), Warn: lipgloss.Color(""),
		Info: lipgloss.Color(""), Danger: lipgloss.Color(""),
		Dim: lipgloss.Color(""), GradStart: "#ffffff", GradEnd: "#ffffff",
		ASCIIOnly: true,
	},
}

// ThemeIndex returns the index matching name (or plain when NO_COLOR is set).
func ThemeIndex(name string) int {
	if name == "" && (os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb") {
		return len(themes) - 1
	}
	want := strings.ToLower(strings.TrimSpace(name))
	for i, th := range themes {
		if th.ID == want {
			return i
		}
	}
	return 0
}

func (th Theme) boxBorder() lipgloss.Border {
	if th.ASCIIOnly {
		return lipgloss.ASCIIBorder()
	}
	return lipgloss.RoundedBorder()
}

func (th Theme) modalBorder() lipgloss.Border {
	if th.ASCIIOnly {
		return lipgloss.ASCIIBorder()
	}
	return lipgloss.DoubleBorder()
}

func (th Theme) badgeStyle(badge string) lipgloss.Style {
	if th.ASCIIOnly {
		return lipgloss.NewStyle().Bold(true)
	}
	var c lipgloss.Color
	switch badge {
	case "SAFE", "RECOMMENDED":
		c = th.Success
	case "REBOOT", "WIP":
		c = th.Warn
	case "PC ONLY":
		c = th.Info
	case "WRITES PHONE", "NOT SUITABLE":
		c = th.Danger
	default:
		c = th.Dim
	}
	return lipgloss.NewStyle().Foreground(c).Bold(true)
}

func (th Theme) renderGlyph(frame int, busy, anim bool) string {
	if th.ASCIIOnly {
		return strings.Join([]string{
			"+---   ---+",
			"|  o   o  |",
			"+---   ---+",
		}, "\n")
	}
	arcColors := []lipgloss.Color{
		lipgloss.Color("#e5e7eb"),
		th.Info,
		lipgloss.Color("#ffffff"),
		th.Accent,
	}
	arcColor := lipgloss.Color("#e5e7eb")
	eyeColor := th.Subtext
	if busy && anim {
		arcColor = arcColors[frame%len(arcColors)]
		eyeColor = th.Info
	} else if th.ID == "niflheim-dusk" {
		arcColor = th.Accent
	}
	arc := lipgloss.NewStyle().Foreground(arcColor).Bold(busy)
	eye := lipgloss.NewStyle().Foreground(eyeColor).Bold(busy)
	return strings.Join([]string{
		arc.Render("╭━━━   ━━━╮"),
		eye.Render("┃  ◉   ◉  ┃"),
		arc.Render("╰━━━   ━━━╯"),
	}, "\n")
}
