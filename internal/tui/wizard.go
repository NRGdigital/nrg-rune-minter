// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/NRGdigital/nrg-runes-minter/internal/bitcoin"
	"github.com/NRGdigital/nrg-runes-minter/internal/config"
)

type wizardStep int

const (
	stepChooseMode wizardStep = iota
	stepRPCFields
	stepAPIFields
	stepConfirmBackup
)

type WizardModel struct {
	configPath string
	step       wizardStep
	modeChoice int // 0 = RPC, 1 = API
	inputs     []textinput.Model
	focus      int
	errMsg     string
	generated  *bitcoin.KeyPair
	resultCfg  *config.Config
	done       bool
	cancelled  bool
}

func NewWizard(configPath string) WizardModel {
	return WizardModel{
		configPath: configPath,
		step:       stepChooseMode,
		modeChoice: 0,
	}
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

func (m *WizardModel) initRPCInputs() {
	def := config.DefaultConfig()
	m.inputs = []textinput.Model{
		makeInput("http://127.0.0.1:8332", def.RPCURL, false),
		makeInput("runes_minter", def.RPCWallet, false),
		makeInput("bc1q... (Native SegWit address in your wallet)", "", false),
		makeInput("RPC username (leave blank if using .cookie)", "", false),
		makeInput("RPC password (leave blank if using .cookie)", "", true),
		makeInput("/path/to/.cookie (optional, overrides user/pass)", "", false),
		makeInput("15", "15", false),
		makeInput("0.15", "0.15", false),
	}
	m.focus = 0
	m.inputs[0].Focus()
}

func (m *WizardModel) initAPIInputs() {
	def := config.DefaultConfig()
	m.inputs = []textinput.Model{
		makeInput("https://mempool.space/api", def.APIBaseURL, false),
		makeInput("y (route API calls through Tor 127.0.0.1:9050? y/n)", "y", false),
		makeInput("127.0.0.1:9050", def.TorSOCKS5, false),
		makeInput("Leave blank to generate a fresh hot WIF key", "", true),
		makeInput("15", "15", false),
		makeInput("0.15", "0.15", false),
	}
	m.focus = 0
	m.inputs[0].Focus()
}

func (m WizardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		k := msg.String()
		if k == "ctrl+c" {
			m.cancelled = true
			return m, tea.Quit
		}

		switch m.step {
		case stepChooseMode:
			switch k {
			case "up", "k", "1":
				m.modeChoice = 0
				if k == "1" {
					m.step = stepRPCFields
					m.initRPCInputs()
				}
			case "down", "j", "2":
				m.modeChoice = 1
				if k == "2" {
					m.step = stepAPIFields
					m.initAPIInputs()
				}
			case "enter":
				if m.modeChoice == 0 {
					m.step = stepRPCFields
					m.initRPCInputs()
				} else {
					m.step = stepAPIFields
					m.initAPIInputs()
				}
			case "q", "esc":
				m.cancelled = true
				return m, tea.Quit
			}
			return m, nil

		case stepRPCFields, stepAPIFields:
			switch k {
			case "esc":
				m.errMsg = ""
				m.step = stepChooseMode
				return m, nil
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
			var cmd tea.Cmd
			m.inputs[m.focus], cmd = m.inputs[m.focus].Update(msg)
			return m, cmd

		case stepConfirmBackup:
			if k == "enter" {
				if err := config.Save(m.configPath, m.resultCfg); err != nil {
					m.errMsg = err.Error()
					return m, nil
				}
				m.done = true
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m WizardModel) submitFields() (tea.Model, tea.Cmd) {
	m.errMsg = ""
	cfg := config.DefaultConfig()

	if m.step == stepRPCFields {
		cfg.Mode = config.ModeRPC
		cfg.RPCURL = strings.TrimSpace(m.inputs[0].Value())
		cfg.RPCWallet = strings.TrimSpace(m.inputs[1].Value())
		cfg.WorkerAddress = strings.TrimSpace(m.inputs[2].Value())
		cfg.RPCUser = strings.TrimSpace(m.inputs[3].Value())
		cfg.RPCPass = strings.TrimSpace(m.inputs[4].Value())
		cfg.RPCCookiePath = strings.TrimSpace(m.inputs[5].Value())

		fee, err := strconv.ParseInt(strings.TrimSpace(m.inputs[6].Value()), 10, 64)
		if err != nil {
			m.errMsg = "Invalid fee_sats number"
			return m, nil
		}
		cfg.FeeSats = fee

		maxFee, err := strconv.ParseFloat(strings.TrimSpace(m.inputs[7].Value()), 64)
		if err != nil {
			m.errMsg = "Invalid max mempool fee rate"
			return m, nil
		}
		cfg.MaxMempoolFeeSatVB = maxFee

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

	// Standalone API Mode
	cfg.Mode = config.ModeAPI
	cfg.APIBaseURL = strings.TrimSpace(m.inputs[0].Value())
	useTorStr := strings.ToLower(strings.TrimSpace(m.inputs[1].Value()))
	cfg.UseTor = useTorStr == "y" || useTorStr == "yes" || useTorStr == "true"
	cfg.TorSOCKS5 = strings.TrimSpace(m.inputs[2].Value())

	wifIn := strings.TrimSpace(m.inputs[3].Value())
	var kp *bitcoin.KeyPair
	var err error
	if wifIn == "" {
		kp, err = bitcoin.GenerateHotKey()
	} else {
		kp, err = bitcoin.LoadHotKey(wifIn)
	}
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	cfg.PrivateWIF = kp.WIF
	cfg.WorkerAddress = kp.Address

	fee, err := strconv.ParseInt(strings.TrimSpace(m.inputs[4].Value()), 10, 64)
	if err != nil {
		m.errMsg = "Invalid fee_sats number"
		return m, nil
	}
	cfg.FeeSats = fee

	maxFee, err := strconv.ParseFloat(strings.TrimSpace(m.inputs[5].Value()), 64)
	if err != nil {
		m.errMsg = "Invalid max mempool fee rate"
		return m, nil
	}
	cfg.MaxMempoolFeeSatVB = maxFee

	if err := cfg.Validate(); err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	m.generated = kp
	m.resultCfg = cfg
	m.step = stepConfirmBackup
	return m, nil
}

func (m WizardModel) View() string {
	var b strings.Builder

	b.WriteString(BannerStyle.Render("NRG RUNES MINTER  •  FIRST-RUN SETUP WIZARD  •  nrg.monster"))
	b.WriteString("\n\n")

	switch m.step {
	case stepChooseMode:
		b.WriteString(TitleStyle.Render("Select Your Operating Mode:") + "\n\n")
		opt1 := "  [1] Connect to my Bitcoin Core node (Sovereign RPC Mode — Recommended)"
		opt2 := "  [2] Standalone API Mode (No Full Node — Local Hot Key + Esplora/Tor)"
		if m.modeChoice == 0 {
			b.WriteString(OrangeStyle.Render("▶ " + strings.TrimSpace(opt1)) + "\n")
			b.WriteString(LabelStyle.Render("    Keys stay inside bitcoind. Supports native Tor onion-only P2P.") + "\n\n")
			b.WriteString(LabelStyle.Render(opt2) + "\n")
		} else {
			b.WriteString(LabelStyle.Render(opt1) + "\n\n")
			b.WriteString(OrangeStyle.Render("▶ " + strings.TrimSpace(opt2)) + "\n")
			b.WriteString(LabelStyle.Render("    Generates an isolated bc1q hot key & grinds 125-vB mints locally.") + "\n")
		}
		b.WriteString("\n" + FooterStyle.Render("Keys: [↑/↓] Select  •  [1/2] Jump  •  [Enter] Continue  •  [Q] Quit"))

	case stepRPCFields:
		labels := []string{
			"Bitcoin Core RPC URL :",
			"Bitcoin Core Wallet  :",
			"Worker bc1q Address  :",
			"RPC Username         :",
			"RPC Password         :",
			"RPC .cookie Path     :",
			"Flat Fee (sats/mint) :",
			"Max Mempool sat/vB   :",
		}
		b.WriteString(OrangeStyle.Render("Mode 1: Sovereign Bitcoin Core JSON-RPC Setup") + "\n\n")
		for i, lbl := range labels {
			prefix := "  "
			if i == m.focus {
				prefix = OrangeStyle.Render("▶ ")
			}
			b.WriteString(fmt.Sprintf("%s%-24s %s\n", prefix, LabelStyle.Render(lbl), m.inputs[i].View()))
		}
		b.WriteString("\n" + FooterStyle.Render("Keys: [Tab/↑/↓] Move  •  [Enter] Next/Save  •  [Esc] Back"))

	case stepAPIFields:
		labels := []string{
			"Esplora API Base URL :",
			"Route via Tor? (y/n) :",
			"Tor SOCKS5 Address   :",
			"Import WIF (optional):",
			"Flat Fee (sats/mint) :",
			"Max Mempool sat/vB   :",
		}
		b.WriteString(OrangeStyle.Render("Mode 2: Standalone API + Local Hot Key Setup") + "\n\n")
		for i, lbl := range labels {
			prefix := "  "
			if i == m.focus {
				prefix = OrangeStyle.Render("▶ ")
			}
			b.WriteString(fmt.Sprintf("%s%-24s %s\n", prefix, LabelStyle.Render(lbl), m.inputs[i].View()))
		}
		b.WriteString("\n" + FooterStyle.Render("Keys: [Tab/↑/↓] Move  •  [Enter] Next/Generate  •  [Esc] Back"))

	case stepConfirmBackup:
		b.WriteString(ActiveCardStyle.Render(fmt.Sprintf(
			"%s\n\n%s %s\n%s %s\n\n%s\n%s",
			OrangeStyle.Render("BACKUP YOUR STANDALONE HOT KEY BEFORE FUNDING!"),
			LabelStyle.Render("Worker Address (fund with 50k–200k sats):"),
			GreenStyle.Render(m.generated.Address),
			LabelStyle.Render("Private Key (WIF — import into UniSat to sweep Runes):"),
			YellowStyle.Render(m.generated.WIF),
			RedStyle.Render("WARNING: Never spend a Rune-bearing UTXO with a non-Rune wallet."),
			LabelStyle.Render("Saved strictly with chmod 0600 to: "+m.configPath),
		)))
		b.WriteString("\n\n" + GreenStyle.Render("Press [Enter] once you have backed up your WIF key to launch the dashboard."))
	}

	if m.errMsg != "" {
		b.WriteString("\n\n" + RedStyle.Render("Error: "+m.errMsg))
	}

	b.WriteString("\n\n" + FooterStyle.Render("Apache-2.0  •  Donate BTC/Runes: "+config.DonationAddress))
	return b.String()
}
