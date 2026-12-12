// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/NRGdigital/nrg-rune-minter/internal/bitcoin"
	"github.com/NRGdigital/nrg-rune-minter/internal/config"
	"github.com/NRGdigital/nrg-rune-minter/internal/engine"
	"github.com/NRGdigital/nrg-rune-minter/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

// Version is injected at build time via -ldflags.
var Version = "v0.1.0-dev"

var errFeeCancelled = errors.New("fee change cancelled")

func applyFeeOverride(cfg *config.Config, feeSats, targetRate string, input io.Reader, output io.Writer) error {
	if feeSats != "" && targetRate != "" {
		return errors.New("use only one of --fee-sats and --target-sat-vb")
	}
	if feeSats == "" && targetRate == "" {
		return nil
	}
	value := feeSats
	if targetRate != "" {
		value = targetRate + " sat/vB"
	}
	fee, err := config.ParseTargetFee(value)
	if err != nil {
		return fmt.Errorf("invalid target fee: %w", err)
	}
	if fee > config.ConfirmFeeSats || float64(fee)/config.MintVBytes > cfg.MaxMempoolFeeSatVB {
		_, _ = fmt.Fprintf(output, "Warning: target %d sats/mint (%.3f sat/vB), max mempool %.3f sat/vB. Type yes to continue: ", fee, float64(fee)/config.MintVBytes, cfg.MaxMempoolFeeSatVB)
		answer, _ := bufio.NewReader(input).ReadString('\n')
		if strings.TrimSpace(strings.ToLower(answer)) != "yes" {
			return errFeeCancelled
		}
	}
	cfg.FeeSats = fee
	return nil
}

func main() {
	defaultPath, err := config.DefaultPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	cfgPath := flag.String("config", defaultPath, "Path to config.json")
	runWizard := flag.Bool("wizard", false, "Force launch of the first-run setup wizard")
	showVersion := flag.Bool("version", false, "Print version and exit")
	feeSats := flag.String("fee-sats", "", "Override target fee in sats/mint")
	targetRate := flag.String("target-sat-vb", "", "Override target fee in sat/vB")
	startPaused := flag.Bool("start-paused", false, "Start monitoring with minting paused")
	flag.Parse()
	if *feeSats != "" && *targetRate != "" {
		fmt.Fprintln(os.Stderr, "Use only one of --fee-sats and --target-sat-vb")
		os.Exit(1)
	}

	if *showVersion {
		fmt.Printf("NRG Rune Minter %s (Apache-2.0 | NRG Digital / nrg.monster)\n", Version)
		return
	}

	forceWizard := *runWizard || !config.Exists(*cfgPath)

	for {
		var cfg *config.Config
		if forceWizard {
			wm := tui.NewWizard(*cfgPath)
			p := tea.NewProgram(wm, tea.WithAltScreen())
			finalModel, err := p.Run()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Setup wizard error: %v\n", err)
				os.Exit(1)
			}
			wiz := finalModel.(tui.WizardModel)
			var ok bool
			cfg, ok = wiz.Result()
			if !ok {
				fmt.Println("Setup cancelled.")
				return
			}
		} else {
			cfg, err = config.Load(*cfgPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to load config (%s): %v\nRun with --wizard to reconfigure.\n", *cfgPath, err)
				os.Exit(1)
			}
		}

		if err := applyFeeOverride(cfg, *feeSats, *targetRate, os.Stdin, os.Stderr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			if errors.Is(err, errFeeCancelled) {
				return
			}
			os.Exit(1)
		}

		backend := bitcoin.NewRPCBackend(cfg)

		ctx, cancel := context.WithCancel(context.Background())
		eng := engine.New(cfg, backend)
		if *startPaused {
			eng.TogglePause()
		}
		go eng.Run(ctx)

		app := tui.NewApp(Version, cfg, eng, ctx, cancel)
		p := tea.NewProgram(app, tea.WithAltScreen())
		finalModel, err := p.Run()
		cancel()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Dashboard error: %v\n", err)
			os.Exit(1)
		}

		if am, ok := finalModel.(tui.AppModel); ok && am.ReopenWizard() {
			forceWizard = true
			continue
		}
		return
	}
}
