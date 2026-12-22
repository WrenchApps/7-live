package domain

import "time"

type Calendar map[string][]Habit

type Period struct {
	Start     string `json:"start"`
	End       string `json:"end"`
	Completed int    `json:"completed"`
	Planned   int    `json:"planned"`
	Percent   *int   `json:"percent"`
}

type History struct {
	Today      string `json:"today"`
	Current    Period `json:"current"`
	Previous   Period `json:"previous"`
	Partial    bool   `json:"partial"`
	Days       []Day  `json:"days"`
	Difference *int   `json:"difference"`
	Streak     int    `json:"streak"`
}

func Periods(today, anchor, period, pillar string) (History, error) {
	if anchor == "" {
		anchor = today
	}
	date, err := time.Parse(time.DateOnly, anchor)
	if err != nil || date.Year() < 2 || anchor > today || (pillar != "" && !ValidPillar(pillar)) {
		return History{}, Invalid
	}
	var start, end, prev time.Time
	switch period {
	case "week":
		start = date.AddDate(0, 0, -(int(date.Weekday())+6)%7)
		end = start.AddDate(0, 0, 6)
		prev = start.AddDate(0, 0, -7)
	case "month":
		start = date.AddDate(0, 0, 1-date.Day())
		end = start.AddDate(0, 1, -1)
		prev = start.AddDate(0, -1, 0)
	default:
		return History{}, Invalid
	}
	prevEnd := start.AddDate(0, 0, -1)
	partial := end.Format(time.DateOnly) >= today
	if partial {
		end, err = time.Parse(time.DateOnly, today)
		if err != nil {
			return History{}, Invalid
		}
		// Civil dates above are parsed in UTC, independent of local DST.
		if comparable := prev.Add(end.Sub(start)); comparable.Before(prevEnd) {
			prevEnd = comparable
		}
	}
	return History{Today: today, Partial: partial,
		Current:  Period{Start: start.Format(time.DateOnly), End: end.Format(time.DateOnly)},
		Previous: Period{Start: prev.Format(time.DateOnly), End: prevEnd.Format(time.DateOnly)}}, nil
}

func (h *History) Summarize(c Calendar, pillar string) {
	for _, p := range []*Period{&h.Previous, &h.Current} {
		start, _ := time.Parse(time.DateOnly, p.Start)
		for date := start; date.Format(time.DateOnly) <= p.End; date = date.AddDate(0, 0, 1) {
			key := date.Format(time.DateOnly)
			var habits []Habit
			for _, item := range c[key] {
				if pillar != "" && item.Pillar != pillar {
					continue
				}
				item.NextTarget = 0
				item.ArchiveTomorrow = false
				habits = append(habits, item)
			}
			day := Summary(key, habits)
			p.Planned += len(habits)
			p.Completed += day.Completed
			if p == &h.Current {
				h.Days = append(h.Days, day)
			}
		}
		p.Percent = percentage(p.Completed, p.Planned)
	}
	if h.Current.Percent != nil && h.Previous.Percent != nil {
		diff := *h.Current.Percent - *h.Previous.Percent
		h.Difference = &diff
	}
}

func Complete(habits []Habit) bool {
	if len(habits) == 0 {
		return false
	}
	for _, h := range habits {
		if h.Total < h.Target {
			return false
		}
	}
	return true
}
