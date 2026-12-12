// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestSessionHints(t *testing.T) {
	for _, tt := range []struct {
		env  map[string]string
		name string
		err  error
		want string
	}{
		{map[string]string{"TMUX": "yes", "STY": "yes"}, "work", nil, "tmux attach -t work"},
		{map[string]string{"TMUX": "yes"}, "", errors.New("missing"), "tmux attach -t rune-tui"},
		{map[string]string{"STY": "yes"}, "", nil, "screen -r"},
		{map[string]string{}, "", nil, "tmux new -s rune-tui"},
	} {
		hint := sessionHint(func(k string) string { return tt.env[k] }, func() (string, error) { return tt.name, tt.err })
		if !strings.Contains(hint, tt.want) {
			t.Errorf("hint %q missing %q", hint, tt.want)
		}
		if got := lipgloss.Height(renderSessionHint(hint, 120, 24)); got != 3 {
			t.Errorf("bordered height = %d", got)
		}
		if got := lipgloss.Height(renderSessionHint(hint, 120, 15)); got != 1 {
			t.Errorf("short height = %d", got)
		}
	}
}
