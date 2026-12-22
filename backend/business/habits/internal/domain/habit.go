package domain

import (
	"errors"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"
)

var (
	Invalid      = errors.New("invalid habit")
	Unauthorized = errors.New("invalid session")
	Missing      = errors.New("habit not found")
	Conflict     = errors.New("outdated day or archived habit")
)

type Goal struct {
	Name   string `json:"name"`
	Pillar string `json:"pillar"`
	Unit   string `json:"unit"`
	Target int32  `json:"target"`
}

func (g *Goal) Validate() error {
	g.Name = strings.TrimSpace(g.Name)
	if g.Name == "" || strings.ContainsRune(g.Name, 0) || utf8.RuneCountInString(g.Name) > 100 || g.Target <= 0 {
		return Invalid
	}
	switch g.Pillar {
	case "food", "water", "sun", "exercise", "air", "rest", "balance", "faith":
	default:
		return Invalid
	}
	switch g.Unit {
	case "cups", "minutes", "portions":
		return nil
	case "check":
		if g.Target == 1 {
			return nil
		}
	}
	return Invalid
}

func ValidateTotal(unit string, total int32) error {
	if total < 0 || (unit == "check" && total > 1) {
		return Invalid
	}
	return nil
}

func ValidateChange(unit string, archived bool, target int32) error {
	if archived {
		return Conflict
	}
	if unit == "check" || target <= 0 {
		return Invalid
	}
	return nil
}

type Habit struct {
	Goal
	ID              int64 `json:"id"`
	Total           int32 `json:"total"`
	NextTarget      int32 `json:"nextTarget,omitempty"`
	ArchiveTomorrow bool  `json:"archiveTomorrow"`
	Done            bool  `json:"done"`
}
type Day struct {
	Date      string  `json:"date"`
	Habits    []Habit `json:"habits"`
	Completed int     `json:"completed"`
	Percent   *int    `json:"percent"`
}

func Summary(date string, habits []Habit) Day {
	if habits == nil {
		habits = []Habit{}
	}
	d := Day{Date: date, Habits: habits}
	for i, h := range habits {
		habits[i].Done = h.Total >= h.Target
		if habits[i].Done {
			d.Completed++
		}
	}
	if n := len(habits); n > 0 {
		percent := (200*d.Completed + n) / (2 * n)
		d.Percent = &percent
	}
	return d
}

// Calendar dates are independent of the server's time zone and DST.
func LocalDate(now time.Time, zone string) (string, error) {
	if zone == "" || zone == "Local" {
		return "", Invalid
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		return "", Invalid
	}
	return now.In(location).Format(time.DateOnly), nil
}
