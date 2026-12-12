// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/NRGdigital/nrg-rune-minter/internal/bitcoin"
	"github.com/NRGdigital/nrg-rune-minter/internal/config"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type WizardModel struct {
	configPath string
	inputs     []textinput.Model
	focus      int
	errMsg     string
	resultCfg  *config.Config
	done       bool
	cancelled  bool
	confirmFee string
}

func NewWizard(configPath string) WizardModel {
	def := config.DefaultConfig()
	m := WizardModel{
		configPath: configPath,
		inputs: []textinput.Model{
			makeInput("http://127.0.0.1:8332", def.RPCURL, false),
			makeInput("runes_minter", def.RPCWallet, false),
			makeInput("bc1q... (Native SegWit address in your Core wallet)", "", false),
			makeInput("RPC username (leave blank if using .cookie)", "", false),
			makeInput("RPC password (leave blank if using .cookie)", "", true),
			makeInput("/path/to/.cookie (overrides user/pass)", "", false),
			makeInput("15", "15", false),
			makeInput("0.15", "0.15", false),
		},
	}
	m.inputs[0].Focus()
	return m
}

func (m WizardModel) Result() (*config.Config, bool) {
	return m.resultCfg, m.done && !m.cancelled
}

func (m WizardModel) Init() tea.Cmd {
	return textinput.Blink
}

func makeInput(placeholder, value string, secret bool) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.SetValue(value)
	ti.Width = 54
	if secret {
		ti.EchoMode = textinput.EchoPassword
		ti.EchoCharacter = '•'
	}
	return ti
}

func (m WizardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "tab", "down":
			m.inputs[m.focus].Blur()
			m.focus = (m.focus + 1) % len(m.inputs)
			return m, m.inputs[m.focus].Focus()
		case "shift+tab", "up":
			m.inputs[m.focus].Blur()
			m.focus = (m.focus - 1 + len(m.inputs)) % len(m.inputs)
			return m, m.inputs[m.focus].Focus()
		case "enter":
			if m.focus < len(m.inputs)-1 {
				m.inputs[m.focus].Blur()
				m.focus++
				return m, m.inputs[m.focus].Focus()
			}
			return m.submitFields()
		}
	}
	var cmd tea.Cmd
	m.inputs[m.focus], cmd = m.inputs[m.focus].Update(msg)
	return m, cmd
}

func (m WizardModel) submitFields() (tea.Model, tea.Cmd) {
	m.errMsg = ""
	cfg := config.DefaultConfig()
	cfg.RPCURL = strings.TrimSpace(m.inputs[0].Value())
	cfg.RPCWallet = strings.TrimSpace(m.inputs[1].Value())
	cfg.WorkerAddress = strings.TrimSpace(m.inputs[2].Value())
	cfg.RPCUser = strings.TrimSpace(m.inputs[3].Value())
	cfg.RPCPass = strings.TrimSpace(m.inputs[4].Value())
	cfg.RPCCookiePath = strings.TrimSpace(m.inputs[5].Value())

	fee, err := config.ParseTargetFee(m.inputs[6].Value())
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	cfg.FeeSats = fee
	maxFee, err := strconv.ParseFloat(strings.TrimSpace(m.inputs[7].Value()), 64)
	if err != nil {
		m.errMsg = "Invalid max mempool fee rate"
		return m, nil
	}
	cfg.MaxMempoolFeeSatVB = maxFee
	if err := cfg.Validate(); err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	if cfg.FeeSats > config.ConfirmFeeSats || float64(cfg.FeeSats)/config.MintVBytes > maxFee {
		key := fmt.Sprintf("%d:%g", cfg.FeeSats, maxFee)
		if m.confirmFee != key {
			m.confirmFee = key
			m.errMsg = fmt.Sprintf("Warning: target %d sats (%.3f sat/vB); max mempool %.3f. Press Enter again to confirm.", cfg.FeeSats, float64(cfg.FeeSats)/config.MintVBytes, maxFee)
			return m, nil
		}
	}
	if _, err := bitcoin.ValidateP2WPKHAddress(cfg.WorkerAddress); err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	if err := config.Save(m.configPath, cfg); err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	m.resultCfg = cfg
	m.done = true
	return m, tea.Quit
}

func (m WizardModel) View() string {
	var b strings.Builder
	b.WriteString(BannerStyle.Render("NRG Rune Minter  •  BITCOIN CORE SETUP  •  nrg.monster"))
	b.WriteString("\n\n")
	b.WriteString(OrangeStyle.Render("Connect to your synced Bitcoin Core mainnet node") + "\n")
	b.WriteString(LabelStyle.Render("Use a dedicated wallet and its bc1q receive address. Keys stay in Bitcoin Core.") + "\n\n")
	labels := []string{
		"Bitcoin Core RPC URL :",
		"Bitcoin Core Wallet  :",
		"Worker bc1q Address  :",
		"RPC Username         :",
		"RPC Password         :",
		"RPC .cookie Path     :",
		"Fee (sats or sat/vB) :",
		"Max Mempool sat/vB   :",
	}
	for i, lbl := range labels {
		prefix := "  "
		if i == m.focus {
			prefix = OrangeStyle.Render("▶ ")
		}
		fmt.Fprintf(&b, "%s%-24s %s\n", prefix, LabelStyle.Render(lbl), m.inputs[i].View())
	}
	b.WriteString("\n" + LabelStyle.Render("Start with an unfunded address to test the connection. Funding enables automatic minting."))
	b.WriteString("\n" + FooterStyle.Render("Keys: [Tab/↑/↓] Move  •  [Enter] Next/Save  •  [Esc/Ctrl+C] Cancel"))
	if m.errMsg != "" {
		b.WriteString("\n\n" + RedStyle.Render("Error: "+m.errMsg))
	}
	b.WriteString("\n\n" + FooterStyle.Render("Apache-2.0  •  Donate BTC/Runes: "+config.DonationAddress))
	return b.String()
}
