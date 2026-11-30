// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/NRGdigital/nrg-runes-minter/internal/bitcoin"
	"github.com/NRGdigital/nrg-runes-minter/internal/config"
	"github.com/NRGdigital/nrg-runes-minter/internal/engine"
	"github.com/NRGdigital/nrg-runes-minter/internal/tui"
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
	flag.Parse()

	if *showVersion {
		fmt.Printf("nrg-runes-minter %s (Apache-2.0 | NRG Digital / nrg.monster)\n", Version)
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
			forceWizard = false
		} else {
			cfg, err = config.Load(*cfgPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to load config (%s): %v\nRun with --wizard to reconfigure.\n", *cfgPath, err)
				os.Exit(1)
			}
		}

		backend, err := buildBackend(cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to initialize backend: %v\nRun with --wizard to fix settings.\n", err)
			os.Exit(1)
		}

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

func buildBackend(cfg *config.Config) (bitcoin.Backend, error) {
	switch cfg.Mode {
	case config.ModeRPC:
		return bitcoin.NewRPCBackend(cfg), nil
	case config.ModeAPI:
		return bitcoin.NewAPIBackend(cfg)
	default:
		return nil, fmt.Errorf("unsupported mode: %s", cfg.Mode)
	}
}
