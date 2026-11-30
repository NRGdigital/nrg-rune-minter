// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/NRGdigital/nrg-runes-minter/internal/bitcoin"
	"github.com/NRGdigital/nrg-runes-minter/internal/config"
	"github.com/NRGdigital/nrg-runes-minter/internal/engine"
)

var (
	radarFrames = []string{
		"[●·······]",
		"[·●······]",
		"[··●·····]",
		"[···●····]",
		"[····●···]",
		"[·····●··]",
		"[······●·]",
		"[·······●]",
		"[······●·]",
		"[·····●··]",
		"[····●···]",
		"[···●····]",
		"[··●·····]",
		"[·●······]",
	}
	flightFrames = []string{
		"⚡ ──▶ ──▶ ──▶",
		"──▶ ⚡ ──▶ ──▶",
		"──▶ ──▶ ⚡ ──▶",
		"──▶ ──▶ ──▶ ⚡",
	}
)

type animTickMsg time.Time
type engineEventMsg engine.Event

type AppModel struct {
	version   string
	cfg       *config.Config
	eng       *engine.Engine
	ctx       context.Context
	cancel    context.CancelFunc

	spinner   spinner.Model
	progBar   progress.Model
	frame     int
	width     int

	state          engine.State
	health         *bitcoin.NetworkHealth
	workers        []bitcoin.WorkerUTXO
	activeWorkerID string
	batchDone      int
	batchTotal     int
	lastTxID       string
	lastVSize      int
	lastLockTime   uint32

	totalConfirmed int
	inFlightCount  int
	totalFeeSats   int64

	flashMessage   string
	flashUntil     time.Time
	logs           []string
	reopenWizard   bool
}

func NewApp(version string, cfg *config.Config, eng *engine.Engine, ctx context.Context, cancel context.CancelFunc) AppModel {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = OrangeStyle

	pb := progress.New(
		progress.WithScaledGradient("#F7931A", "#22C55E"),
		progress.WithoutPercentage(),
	)
	pb.Width = 42

	return AppModel{
		version: version,
		cfg:     cfg,
		eng:     eng,
		ctx:     ctx,
		cancel:  cancel,
		spinner: sp,
		progBar: pb,
		width:   96,
		state:   engine.StateInitializing,
		logs:    []string{"NRG Runes Minter booted. Target: UNCOMMON•GOODS (1:0) @ 125 vB."},
	}
}

func (m AppModel) ReopenWizard() bool {
	return m.reopenWizard
}

func waitEngineEvent(ch <-chan engine.Event) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		return engineEventMsg(ev)
	}
}

func animTick() tea.Cmd {
	return tea.Tick(130*time.Millisecond, func(t time.Time) tea.Msg {
		return animTickMsg(t)
	})
}

func (m AppModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		animTick(),
		waitEngineEvent(m.eng.Events()),
	)
}

func (m *AppModel) addLog(line string) {
	ts := time.Now().Format("15:04:05")
	m.logs = append(m.logs, fmt.Sprintf("[%s] %s", ts, line))
	if len(m.logs) > 9 {
		m.logs = m.logs[len(m.logs)-9:]
	}
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		if m.width > 54 {
			m.progBar.Width = min(56, m.width-38)
		}
		return m, nil

	case tea.KeyMsg:
		switch strings.ToLower(msg.String()) {
		case "q", "ctrl+c":
			m.cancel()
			return m, tea.Quit
		case "p":
			m.eng.TogglePause()
			return m, nil
		case "t":
			m.addLog("Manual health & mempool refresh triggered...")
			m.eng.TriggerCheck(m.ctx)
			return m, nil
		case "w":
			m.reopenWizard = true
			m.cancel()
			return m, tea.Quit
		}

	case animTickMsg:
		m.frame++
		return m, animTick()

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case engineEventMsg:
		ev := engine.Event(msg)
		if ev.State != "" {
			m.state = ev.State
		}
		if ev.Health != nil {
			m.health = ev.Health
		}
		if ev.Workers != nil {
			m.workers = ev.Workers
		}
		m.totalConfirmed = ev.TotalConfirmed
		m.inFlightCount = ev.InFlightCount
		m.totalFeeSats = ev.TotalFeeSats

		switch ev.Kind {
		case "progress":
			m.activeWorkerID = ev.ActiveWorkerID
			m.batchDone = ev.BatchDone
			m.batchTotal = ev.BatchTotal
			m.lastTxID = ev.LastTxID
			m.lastVSize = ev.LastVSize
			m.lastLockTime = ev.LastLockTime
			m.addLog(ev.Message)
		case "confirmed":
			m.flashMessage = fmt.Sprintf("★ %s  |  Session Total: %d ⧉", ev.Message, ev.TotalConfirmed)
			m.flashUntil = time.Now().Add(8 * time.Second)
			m.addLog("CONFIRMED: " + ev.Message)
		case "log", "error", "state":
			if ev.Message != "" {
				m.addLog(ev.Message)
			}
		}
		return m, waitEngineEvent(m.eng.Events())
	}
	return m, nil
}

func (m AppModel) View() string {
	var b strings.Builder

	// 1. Header Banner
	headerLeft := fmt.Sprintf("NRG RUNES MINTER %s  •  UNCOMMON•GOODS (1:0)  •  nrg.monster", m.version)
	b.WriteString(BannerStyle.Render(headerLeft))
	b.WriteString("\n")

	// 2. Confirmation Celebration Flash Banner (when a block confirms a batch)
	if time.Now().Before(m.flashUntil) && m.flashMessage != "" {
		if m.frame%2 == 0 {
			b.WriteString(ConfirmFlashStyle.Render(m.flashMessage) + "\n")
		} else {
			b.WriteString(OrangeStyle.Render("  " + m.flashMessage) + "\n")
		}
	}

	// 3. Telemetry & Network Card
	backendLine := m.cfg.Mode
	heightStr := "..."
	feeStr := "..."
	gateBadge := LabelStyle.Render("CHECKING")
	torBadge := YellowStyle.Render("CLEARNET")

	if m.health != nil {
		backendLine = fmt.Sprintf("%s  (%s)", m.health.BackendName, m.health.Detail)
		heightStr = fmt.Sprintf("#%d", m.health.BlockHeight)
		feeStr = fmt.Sprintf("%.3f sat/vB  (%d txs)", m.health.MempoolMinSatV, m.health.MempoolTxCount)
		if m.health.MempoolMinSatV <= m.cfg.MaxMempoolFeeSatVB {
			gateBadge = GreenStyle.Render(fmt.Sprintf("GATE OPEN (<= %.2f s/vB)", m.cfg.MaxMempoolFeeSatVB))
		} else {
			gateBadge = RedStyle.Render(fmt.Sprintf("CIRCUIT BREAKER (> %.2f s/vB)", m.cfg.MaxMempoolFeeSatVB))
		}
		if m.health.TorVerified {
			torBadge = GreenStyle.Render(fmt.Sprintf("TOR ON | LEAKED IPs: %d", m.health.LeakedIPs))
		} else if m.health.TorEnabled {
			torBadge = YellowStyle.Render(fmt.Sprintf("TOR PARTIAL | LOCAL IPs: %d", m.health.LeakedIPs))
		}
	}

	netPanel := CardStyle.Render(fmt.Sprintf(
		"%s %s   %s %s\n%s %s   %s %s   %s %s\n%s %s",
		LabelStyle.Render("Backend:"), ValueStyle.Render(backendLine),
		LabelStyle.Render("Privacy:"), torBadge,
		LabelStyle.Render("Tip:"), CyanStyle.Render(heightStr),
		LabelStyle.Render("Mempool Floor:"), ValueStyle.Render(feeStr),
		LabelStyle.Render("Status:"), gateBadge,
		LabelStyle.Render("Worker Addr:"), OrangeStyle.Render(m.cfg.WorkerAddress),
	))
	b.WriteString(netPanel + "\n")

	// 4. Live Animated Action Panel (Waiting / Grinding / In-Flight / Paused)
	b.WriteString(m.renderActivityPanel() + "\n")

	// 5. Worker UTXO Table & Session Stats
	b.WriteString(m.renderWorkersPanel() + "\n")

	// 6. Live Event Log
	var logLines []string
	logLines = append(logLines, TitleStyle.Render("Live Telemetry Log"))
	for _, l := range m.logs {
		logLines = append(logLines, LabelStyle.Render("  "+l))
	}
	b.WriteString(CardStyle.Render(strings.Join(logLines, "\n")) + "\n")

	// 7. Hotkeys & Donation Footer
	b.WriteString(FooterStyle.Render("[P] Pause/Resume   [T] Refresh Now   [W] Re-run Setup Wizard   [Q] Safe Quit") + "\n")
	b.WriteString(FooterStyle.Render("Apache-2.0 Open Source  •  Donate BTC or Runes: ") + OrangeStyle.Render(config.DonationAddress) + "\n")
	return b.String()
}

func (m AppModel) renderActivityPanel() string {
	radar := CyanStyle.Render(radarFrames[m.frame%len(radarFrames)])
	flight := OrangeStyle.Render(flightFrames[m.frame%len(flightFrames)])

	switch m.state {
	case engine.StateGrinding:
		pct := 0.0
		if m.batchTotal > 0 {
			pct = float64(m.batchDone) / float64(m.batchTotal)
		}
		title := fmt.Sprintf("%s GRINDING LOW-R 125 vB & BROADCASTING  %s", m.spinner.View(), flight)
		bar := fmt.Sprintf("%s  %s", m.progBar.ViewAs(pct), OrangeStyle.Render(fmt.Sprintf("%d/%d txs @ %d sats", m.batchDone, m.batchTotal, m.cfg.FeeSats)))
		detail := LabelStyle.Render(fmt.Sprintf("Worker %s...  |  Last: %s (%d vB, locktime=%d)", m.activeWorkerID, shortHash(m.lastTxID), m.lastVSize, m.lastLockTime))
		return ActiveCardStyle.Render(title + "\n" + bar + "\n" + detail)

	case engine.StateWaiting:
		var line1, line2 string
		if m.inFlightCount > 0 {
			line1 = fmt.Sprintf("%s IN-FLIGHT MEMPOOL QUEUE  %s  %s", m.spinner.View(), flight, OrangeStyle.Render(fmt.Sprintf("%d ⧉ UNCONFIRMED", m.inFlightCount)))
			line2 = fmt.Sprintf("%s Waiting for next block confirmation (24-tx ancestor cap respected; polling every %ds)", radar, m.cfg.PollIntervalSec)
		} else {
			line1 = fmt.Sprintf("%s STANDBY — SCANNING FOR CONFIRMED WORKER UTXOs  %s", m.spinner.View(), radar)
			line2 = LabelStyle.Render(fmt.Sprintf("Polling every %ds  |  Target fee: %d sats (0.120 sat/vB @ 125 vB)", m.cfg.PollIntervalSec, m.cfg.FeeSats))
		}
		return CardStyle.Render(line1 + "\n" + line2)

	case engine.StateFeePaused:
		return CardStyle.Render(
			YellowStyle.Render(fmt.Sprintf("%s FEE CIRCUIT BREAKER ACTIVE  %s", m.spinner.View(), radar)) + "\n" +
				LabelStyle.Render(fmt.Sprintf("Mempool floor exceeds %.2f sat/vB limit. Automatically resumes when organic demand cools.", m.cfg.MaxMempoolFeeSatVB)),
		)

	case engine.StateUserPaused:
		return CardStyle.Render(
			YellowStyle.Render("❚❚ PAUSED BY OPERATOR") + "\n" +
				LabelStyle.Render("In-flight transactions remain safe in mempool. Press [P] to resume automatic waves."),
		)

	case engine.StateNoFunds:
		return ActiveCardStyle.Render(
			YellowStyle.Render(fmt.Sprintf("%s AWAITING WORKER FUNDING  %s", m.spinner.View(), radar)) + "\n" +
				fmt.Sprintf("Send >= %d sats to %s (split into 2–4 UTXOs for parallel 24-tx waves).", m.cfg.MinEligibleWorkerSats(), OrangeStyle.Render(m.cfg.WorkerAddress)),
		)

	case engine.StateError:
		return CardStyle.Render(
			RedStyle.Render("✖ BACKEND CONNECTION ISSUE — RETRYING AUTOMATICALLY") + "\n" +
				LabelStyle.Render("Check the log below or press [W] to edit RPC/API settings."),
		)

	default:
		return CardStyle.Render(fmt.Sprintf("%s Connecting to Bitcoin backend and scanning worker UTXOs... %s", m.spinner.View(), radar))
	}
}

func (m AppModel) renderWorkersPanel() string {
	var totalSats int64
	var totalRunway int64
	var rows []string

	rows = append(rows, fmt.Sprintf(
		"%s   %s %s   %s %s   %s %s",
		TitleStyle.Render("Worker UTXOs"),
		LabelStyle.Render("Confirmed:"), GreenStyle.Render(fmt.Sprintf("%d ⧉", m.totalConfirmed)),
		LabelStyle.Render("In-Flight:"), OrangeStyle.Render(fmt.Sprintf("%d ⧉", m.inFlightCount)),
		LabelStyle.Render("Session Fees:"), ValueStyle.Render(fmt.Sprintf("%d sats", m.totalFeeSats)),
	))

	if len(m.workers) == 0 {
		rows = append(rows, LabelStyle.Render("  No UTXOs detected yet on worker address."))
	} else {
		rows = append(rows, LabelStyle.Render("  UTXO                 BALANCE       STATUS         EST. RUNWAY"))
		for i, u := range m.workers {
			totalSats += u.AmountSats
			runway := int64(0)
			if u.AmountSats > m.cfg.MinReserveSats {
				runway = (u.AmountSats - m.cfg.MinReserveSats) / m.cfg.FeeSats
			}
			totalRunway += runway

			status := GreenStyle.Render(fmt.Sprintf("CONF (%d)", u.Confirmations))
			if u.Confirmations == 0 {
				status = OrangeStyle.Render("MEMPOOL (0)")
			} else if u.AmountSats < m.cfg.MinEligibleWorkerSats() {
				status = YellowStyle.Render("RESERVE FLOOR")
			}

			if i < 6 {
				rows = append(rows, fmt.Sprintf("  %-18s  %8d sats  %-22s  ~%d ⧉",
					fmt.Sprintf("%s:%d", shortHash(u.TxID), u.Vout),
					u.AmountSats,
					status,
					runway,
				))
			}
		}
		if len(m.workers) > 6 {
			rows = append(rows, LabelStyle.Render(fmt.Sprintf("  ... +%d more worker UTXOs", len(m.workers)-6)))
		}
		rows = append(rows, LabelStyle.Render(fmt.Sprintf("  Total Balance: %d sats  |  Combined Runway: ~%d mints (600-sat floor/worker)", totalSats, totalRunway)))
	}

	return CardStyle.Render(lipgloss.JoinVertical(lipgloss.Left, rows...))
}

func shortHash(txid string) string {
	if len(txid) <= 12 {
		return txid
	}
	return txid[:12] + "…"
}
