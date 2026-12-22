package usecases

import (
	"context"
	"seven/habits/internal/domain"
	"time"
)

type Reader interface {
	Range(context.Context, int64, string, string) (domain.Calendar, error)
}
type History struct{ Reader Reader }

func (h History) Execute(ctx context.Context, account int64, today, anchor, period, pillar string) (domain.History, error) {
	result, err := domain.Periods(today, anchor, period, pillar)
	if err != nil {
		return domain.History{}, err
	}
	calendar, err := h.Reader.Range(ctx, account, result.Previous.Start, result.Current.End)
	if err != nil {
		return domain.History{}, err
	}
	result.Summarize(calendar, pillar)
	_, streak, err := current(ctx, h.Reader, account, today)
	result.Streak = streak
	return result, err
}

// Walk backwards in bounded batches. Only today may be skipped.
func current(ctx context.Context, reader Reader, account int64, today string) ([]domain.Habit, int, error) {
	end, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return nil, 0, domain.Invalid
	}
	var habits []domain.Habit
	count := 0
	for {
		start := end.AddDate(0, 0, -30)
		calendar, err := reader.Range(ctx, account, start.Format(time.DateOnly), end.Format(time.DateOnly))
		if err != nil {
			return nil, 0, err
		}
		for !end.Before(start) {
			key := end.Format(time.DateOnly)
			if key == today {
				habits = calendar[key]
			}
			if domain.Complete(calendar[key]) {
				count++
			} else if key != today {
				return habits, count, nil
			}
			end = end.AddDate(0, 0, -1)
		}
	}
}
