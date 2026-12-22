package domain

import "testing"

func TestPeriodBoundaries(t *testing.T) {
	for _, tc := range []struct{ today, period, start, previous, prevEnd string }{
		{"2026-01-01", "week", "2025-12-29", "2025-12-22", "2025-12-25"},
		{"2026-03-31", "month", "2026-03-01", "2026-02-01", "2026-02-28"},
		{"2024-03-30", "month", "2024-03-01", "2024-02-01", "2024-02-29"},
		{"2026-12-01", "month", "2026-12-01", "2026-11-01", "2026-11-01"},
	} {
		h, err := Periods(tc.today, "", tc.period, "")
		if err != nil || !h.Partial || h.Current.Start != tc.start || h.Current.End != tc.today || h.Previous.Start != tc.previous || h.Previous.End != tc.prevEnd {
			t.Fatal(tc, h, err)
		}
	}
	for _, args := range [][3]string{{"2025-02-29", "month", ""}, {"2027-01-01", "week", ""}, {"", "year", ""}, {"", "month", "invalid"}} {
		if _, err := Periods("2026-03-01", args[0], args[1], args[2]); err != Invalid {
			t.Fatal(args)
		}
	}
}
