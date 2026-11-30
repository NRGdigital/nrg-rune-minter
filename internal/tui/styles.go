// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package tui

import "github.com/charmbracelet/lipgloss"

var (
	ColorOrange = lipgloss.Color("#F7931A")
	ColorGreen  = lipgloss.Color("#22C55E")
	ColorCyan   = lipgloss.Color("#38BDF8")
	ColorYellow = lipgloss.Color("#FACC15")
	ColorRed    = lipgloss.Color("#EF4444")
	ColorMuted  = lipgloss.Color("#94A3B8")
	ColorBorder = lipgloss.Color("#334155")
	ColorDarkBg = lipgloss.Color("#0F172A")
	ColorWhite  = lipgloss.Color("#F8FAFC")

	BannerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorOrange).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorOrange).
			Padding(0, 2)

	CardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorBorder).
			Padding(0, 2)

	ActiveCardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorOrange).
			Padding(0, 2)

	ConfirmFlashStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorDarkBg).
				Background(ColorGreen).
				Padding(0, 2)

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorWhite)

	LabelStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	ValueStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorWhite)

	OrangeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorOrange)

	GreenStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorGreen)

	CyanStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorCyan)

	YellowStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorYellow)

	RedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorRed)

	FooterStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			Padding(0, 1)
)
