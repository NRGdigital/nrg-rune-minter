// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package config

import "testing"

func TestParseTargetFee(t *testing.T) {
	for _, tt := range []struct {
		input   string
		want    int64
		invalid bool
	}{
		{"15", 15, false}, {"0.12 sat/vB", 15, false}, {"0.121 sat/vB", 16, false}, {"125 sats", 125, false},
		{"0.56 sat/vB", 70, false}, {"1e-1 sat/vB", 13, false},
		{"12", 0, true}, {"10001", 0, true}, {"NaN sat/vB", 0, true}, {"Inf sat/vB", 0, true}, {"-1 sat/vB", 0, true},
	} {
		got, err := ParseTargetFee(tt.input)
		if (err != nil) != tt.invalid || (!tt.invalid && got != tt.want) {
			t.Errorf("%q: got %d, %v", tt.input, got, err)
		}
	}
}
