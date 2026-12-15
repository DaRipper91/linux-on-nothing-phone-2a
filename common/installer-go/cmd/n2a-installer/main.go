// Command n2a-installer runs the Go Bubble Tea Nothing Phone (2a) Linux installer.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/tui"
)

func main() {
	listFlag := flag.Bool("list", false, "list distros without starting the TUI")
	dumpFlag := flag.Bool("dump", false, "render one static TUI frame to stdout and exit (read-only)")
	themeFlag := flag.String("theme", "", "theme: nothing-dark, niflheim-dusk, high-contrast, plain")
	noAnim := flag.Bool("no-anim", false, "disable Glyph pulse animations")
	repoFlag := flag.String("repo", "", "path to nothing-2a-linux repository root")
	workFlag := flag.String("work-root", "", "path to workshop directory")
	flag.Parse()

	repo := *repoFlag
	if repo == "" {
		repo = core.RepoRoot()
	}

	if *listFlag {
		distros, err := core.LoadDistros(repo)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, d := range distros {
			fmt.Printf("%-14s %s\n", d.Name, d.Status)
		}
		return
	}

	m, err := tui.New(tui.Options{
		Repo:     repo,
		WorkRoot: *workFlag,
		Theme:    *themeFlag,
		NoAnim:   *noAnim,
		NoScan:   *dumpFlag,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if *dumpFlag {
		fmt.Println(m.View())
		return
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
