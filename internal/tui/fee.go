// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/NRGdigital/nrg-rune-minter/internal/config"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func (m AppModel) updateFeeModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.feeEditing = false
		return m, nil
	case "tab", "shift+tab", "up", "down":
		m.feeInputs[m.feeFocus].Blur()
		m.feeFocus = 1 - m.feeFocus
		return m, m.feeInputs[m.feeFocus].Focus()
	case "enter":
		fee, err := config.ParseTargetFee(m.feeInputs[0].Value())
		if err != nil {
			m.feeMessage = err.Error()
			m.feeConfirm = false
			return m, nil
		}
		limit, err := strconv.ParseFloat(strings.TrimSpace(m.feeInputs[1].Value()), 64)
		if err != nil || math.IsNaN(limit) || math.IsInf(limit, 0) || limit <= 0 {
			m.feeMessage = "Max Mempool sat/vB must be positive and finite"
			m.feeConfirm = false
			return m, nil
		}
		warning := ""
		if float64(fee)/config.MintVBytes > limit {
			warning = "Warning: target rate exceeds Max Mempool sat/vB. "
		}
		if (fee > config.ConfirmFeeSats || warning != "") && !m.feeConfirm {
			m.feeConfirm = true
			m.feeMessage = fmt.Sprintf("%sApply %d sats/mint (%.3f sat/vB)? Press Enter again to confirm.", warning, fee, float64(fee)/config.MintVBytes)
			return m, nil
		}
		if err := m.eng.SetTargetFee(fee, limit); err != nil {
			m.feeMessage = err.Error()
			return m, nil
		}
		m.cfg.FeeSats, m.cfg.MaxMempoolFeeSatVB = fee, limit
		m.feeEditing = false
		m.addLog(fmt.Sprintf("Target fee set to %d sats (%.3f sat/vB); max mempool %.3f sat/vB", fee, float64(fee)/config.MintVBytes, limit))
		m.eng.TriggerCheck(m.ctx)
		return m, nil
	}
	m.feeConfirm = false
	m.feeMessage = ""
	var cmd tea.Cmd
	m.feeInputs[m.feeFocus], cmd = m.feeInputs[m.feeFocus].Update(msg)
	return m, cmd
}

func (m AppModel) feeModalView() string {
	return BannerStyle.Render("Target fee") + "\n" + CardStyle.Render(
		"Target (sats or sat/vB): "+m.feeInputs[0].View()+"\n"+
			"Max Mempool sat/vB:      "+m.feeInputs[1].View()+"\n"+
			YellowStyle.Render(m.feeMessage)+"\n"+
			"[Tab] Switch field  [Enter] Apply  [Esc] Cancel")
}

// fitDashboard retains the title and footer when a terminal is too short.
func fitDashboard(view string, width, height int) string {
	lines := strings.Split(view, "\n")
	if height > 0 && len(lines) > height {
		footer := 5
		if height < 24 {
			footer = 3
		}
		footer = min(footer, max(0, height-1))
		lines = append(append([]string{}, lines[:height-footer]...), lines[len(lines)-footer:]...)
	}
	if width > 0 {
		for i, line := range lines {
			lines[i] = ansi.Truncate(line, width, "")
		}
	}
	return strings.Join(lines, "\n")
}
