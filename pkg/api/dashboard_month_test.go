// SPDX-FileCopyrightText: 2026 RAJ ARYAN
// SPDX-License-Identifier: GPL-2.0-only

package api

import (
	"testing"
	"time"
)

func TestDashboardMonthStartUsesUTC(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{"west of UTC", time.Date(2026, 2, 28, 16, 30, 0, 0, time.FixedZone("west", -8*3600)), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)},
		{"east of UTC", time.Date(2026, 3, 1, 1, 30, 0, 0, time.FixedZone("east", 2*3600)), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)},
		{"year boundary", time.Date(2026, 12, 31, 20, 0, 0, 0, time.FixedZone("west", -8*3600)), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dashboardMonthStart(tt.now); !got.Equal(tt.want) || got.Location() != time.UTC {
				t.Fatalf("dashboardMonthStart(%v) = %v, want %v", tt.now, got, tt.want)
			}
		})
	}
}
