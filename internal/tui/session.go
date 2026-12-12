// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// sessionHint is injected from environment and a command lookup to make detection testable.
func sessionHint(getenv func(string) string, tmuxSession func() (string, error)) string {
	if getenv("TMUX") != "" {
		name, err := tmuxSession()
		name = strings.TrimSpace(name)
		if err != nil || name == "" {
			name = "rune-tui"
		}
		return fmt.Sprintf("Session (tmux): Detach [Ctrl+b, then d]  •  Reopen: tmux attach -t %s", name)
	}
	if getenv("STY") != "" {
		return "Session (screen): Detach [Ctrl+a, then d]  •  Reopen: screen -r"
	}
	return "Background Tip: Run inside tmux (tmux new -s rune-tui) to detach [Ctrl+b, d] & reopen [tmux attach -t rune-tui]"
}

func detectSessionHint() string {
	return sessionHint(os.Getenv, func() (string, error) {
		out, err := exec.Command("tmux", "display-message", "-p", "#S").Output()
		return string(out), err
	})
}

func renderSessionHint(hint string, width, height int) string {
	if width < 1 {
		width = 96
	}
	if ansi.StringWidth(hint) > width-2 {
		switch {
		case strings.HasPrefix(hint, "Background Tip:"):
			hint = "tmux new -s rune-tui | Detach: Ctrl+b, d | Reopen: tmux attach -t rune-tui"
		case strings.HasPrefix(hint, "Session (tmux):"):
			hint = strings.Replace(hint, "Session (tmux): Detach [Ctrl+b, then d]  •  Reopen: ", "tmux: Ctrl+b, d | Reopen: ", 1)
		case strings.HasPrefix(hint, "Session (screen):"):
			hint = "screen: Ctrl+a, d | Reopen: screen -r"
		}
	}
	if height > 0 && height < 24 {
		return FooterStyle.Render(lipgloss.NewStyle().MaxWidth(max(1, width-2)).Render(hint))
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorBorder).Foreground(ColorMuted).MaxWidth(width).Render(hint)
}
