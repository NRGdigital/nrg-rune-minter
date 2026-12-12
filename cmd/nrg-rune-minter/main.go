// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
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

		if *feeSats != "" || *targetRate != "" {
			input := *feeSats
			if *targetRate != "" {
				input = *targetRate + " sat/vB"
			}
			fee, err := config.ParseTargetFee(input)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Invalid target fee: %v\n", err)
				os.Exit(1)
			}
			if fee > config.ConfirmFeeSats || float64(fee)/config.MintVBytes > cfg.MaxMempoolFeeSatVB {
				fmt.Fprintf(os.Stderr, "Warning: target %d sats/mint (%.3f sat/vB), max mempool %.3f sat/vB. Type yes to continue: ", fee, float64(fee)/config.MintVBytes, cfg.MaxMempoolFeeSatVB)
				answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
				if strings.TrimSpace(strings.ToLower(answer)) != "yes" {
					fmt.Fprintln(os.Stderr, "Fee change cancelled.")
					return
				}
			}
			cfg.FeeSats = fee
		}

		backend := bitcoin.NewRPCBackend(cfg)

		ctx, cancel := context.WithCancel(context.Background())
		eng := engine.New(cfg, backend)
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
