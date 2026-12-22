package usecases

import (
	"context"
	"seven/habits/internal/domain"
	"testing"
	"time"
)

type fixture domain.Calendar

func (f fixture) Range(_ context.Context, _ int64, start, end string) (domain.Calendar, error) {
	out := domain.Calendar{}
	for date, hs := range f {
		if date >= start && date <= end {
			out[date] = hs
		}
	}
	return out, nil
}
func sample(pillar string, total int32) domain.Habit {
	return domain.Habit{Goal: domain.Goal{Pillar: pillar, Target: 1}, Total: total}
}

func TestHistoricalWeek(t *testing.T) {
	f := fixture{"2026-05-04": {sample("water", 1), sample("rest", 1)}, "2026-05-05": {sample("water", 1), sample("rest", 0)}, "2026-05-06": {sample("water", 0), sample("rest", 0)}}
	h, err := (History{f}).Execute(context.Background(), 1, "2026-06-01", "2026-05-10", "week", "")
	if err != nil || h.Current.Start != "2026-05-04" || len(h.Days) != 7 || h.Current.Planned != 6 || h.Current.Completed != 3 || *h.Current.Percent != 50 || h.Difference != nil {
		t.Fatal(h, err)
	}
	for _, day := range h.Days[3:] {
		if day.Percent != nil || len(day.Habits) != 0 {
			t.Fatal(day)
		}
	}
	if h.Days[1].Habits[1].Done || !h.Days[1].Habits[0].Done {
		t.Fatal(h.Days[1])
	}
}
func TestMonthComparison(t *testing.T) {
	f := fixture{"2026-04-01": {sample("water", 1), sample("water", 0)}, "2026-05-01": {sample("water", 1), sample("water", 1), sample("water", 1), sample("water", 0), sample("air", 0)}}
	h, err := (History{f}).Execute(context.Background(), 1, "2026-06-01", "2026-05-15", "month", "water")
	if err != nil || *h.Current.Percent != 75 || *h.Previous.Percent != 50 || *h.Difference != 25 || h.Partial || h.Previous.End != "2026-04-30" {
		t.Fatal(h, err)
	}
}
func TestStreak(t *testing.T) {
	f := fixture{"2026-05-01": {sample("water", 1)}, "2026-05-03": {sample("rest", 1)}, "2026-05-04": {sample("water", 1)}, "2026-05-05": {sample("rest", 0)}}
	for i, want := range []int{2, 3, 2} {
		f["2026-05-05"][0].Total = int32(i % 2)
		h, err := (History{f}).Execute(context.Background(), 1, "2026-05-05", "2026-02-01", "week", "air")
		if err != nil || h.Streak != want || h.Current.Percent != nil || h.Difference != nil {
			t.Fatal(h, err)
		}
		d, err := (Today{f}).Execute(context.Background(), 1, "2026-05-05")
		if err != nil || *d.Streak != want {
			t.Fatal(d, err)
		}
	}
	date, _ := time.Parse(time.DateOnly, "2026-09-01")
	for i := 0; i < 65; i++ {
		f[date.AddDate(0, 0, -i).Format(time.DateOnly)] = []domain.Habit{sample("water", 1)}
	}
	_, n, err := current(context.Background(), f, 1, "2026-09-01")
	if err != nil || n != 65 {
		t.Fatal(n, err)
	}
}
