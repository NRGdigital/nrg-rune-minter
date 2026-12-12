// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/NRGdigital/nrg-rune-minter/internal/config"
)

func TestFeeOverrideSafety(t *testing.T) {
	for _, tc := range []struct {
		name, sats, rate, answer string
		limit                    float64
		want                     int64
		wantErr, warning         bool
	}{
		{"safe", "15", "", "", 0.15, 15, false, false},
		{"boundary", "125", "", "", 2, 125, false, false},
		{"high declined", "126", "", "no\n", 2, 15, true, true},
		{"high approved", "126", "", "yes\n", 2, 126, false, true},
		{"above gate declined", "20", "", "no\n", 0.15, 15, true, true},
		{"rate approved", "", "0.16", "yes\n", 0.15, 20, false, true},
		{"hard cap", "10001", "", "yes\n", 100, 15, true, false},
		{"conflict", "15", "0.12", "yes\n", 2, 15, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.DefaultConfig()
			cfg.MaxMempoolFeeSatVB = tc.limit
			var output bytes.Buffer
			err := applyFeeOverride(cfg, tc.sats, tc.rate, strings.NewReader(tc.answer), &output)
			if (err != nil) != tc.wantErr || cfg.FeeSats != tc.want {
				t.Fatalf("fee=%d err=%v", cfg.FeeSats, err)
			}
			if strings.Contains(output.String(), "Warning:") != tc.warning {
				t.Fatalf("warning output: %q", output.String())
			}
			if tc.name == "high declined" && !errors.Is(err, errFeeCancelled) {
				t.Fatalf("expected cancellation, got %v", err)
			}
		})
	}
}
