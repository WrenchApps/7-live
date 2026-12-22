package domain

import (
	"testing"
	"time"
)

func TestLocalDate(t *testing.T) {
	now := time.Date(2026, 1, 1, 2, 59, 59, 0, time.UTC)
	if day, err := LocalDate(now, "America/Sao_Paulo"); err != nil || day != "2025-12-31" {
		t.Fatal(day, err)
	}
	if day, _ := LocalDate(now.Add(time.Second), "America/Sao_Paulo"); day != "2026-01-01" {
		t.Fatal(day)
	}
	if _, err := LocalDate(now, "invalid"); err != Invalid {
		t.Fatal(err)
	}
}
func TestSummary(t *testing.T) {
	if Summary("", nil).Percent != nil {
		t.Fatal("empty day")
	}
	for _, tc := range []struct{ n, completed, want int }{{8, 1, 13}, {3, 2, 67}, {3, 1, 33}, {2, 2, 100}, {2, 0, 0}} {
		habits := make([]Habit, tc.n)
		for i := range habits {
			habits[i].Target = 8
			if i < tc.completed {
				habits[i].Total = 12
			}
		}
		d := Summary("", habits)
		if *d.Percent != tc.want || d.Completed != tc.completed {
			t.Fatal(tc, *d.Percent)
		}
	}
}
func TestGoal(t *testing.T) {
	for _, g := range []Goal{{" ", "air", "minutes", 1}, {"A", "bad", "cups", 1}, {"A", "sun", "check", 2}, {"A", "food", "portions", 0}, {"A", "water", "litres", 8}} {
		if g.Validate() != Invalid {
			t.Fatal(g)
		}
	}
}
