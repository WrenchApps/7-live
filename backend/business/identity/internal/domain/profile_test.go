package domain

import (
	"testing"
	"time"
)

func TestProfileValidation(t *testing.T) {
	now := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	for _, date := range []string{"2026-12-23", "2025-02-29", "0000-01-01", "invalid"} {
		p := ProfileEdit{Name: "Ana", BirthDate: &date}
		if p.Validate(now) != Invalid {
			t.Fatal(date)
		}
	}
	for _, goals := range [][]string{{"food", "food"}, {"missing"}} {
		p := ProfileEdit{Name: "Ana", Goals: &goals}
		if p.Validate(now) != Invalid {
			t.Fatal(goals)
		}
	}
	for _, date := range []string{"2026-12-22", "2000-02-29", ""} {
		p := ProfileEdit{Name: "  Ana ", BirthDate: &date}
		if p.Validate(now) != nil || p.Name != "Ana" {
			t.Fatal(date)
		}
	}
}
