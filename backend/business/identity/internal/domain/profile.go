package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Profile struct {
	Name      string   `json:"name"`
	BirthDate string   `json:"birthDate"`
	Church    string   `json:"church"`
	District  string   `json:"district"`
	Goals     []string `json:"goals"`
	Reminders bool     `json:"reminders"`
}

// Nil preserves the existing value. Empty strings and lists explicitly clear it.
type ProfileEdit struct {
	Name      string    `json:"name"`
	BirthDate *string   `json:"birthDate"`
	Church    *string   `json:"church"`
	District  *string   `json:"district"`
	Goals     *[]string `json:"goals"`
	Reminders *bool     `json:"reminders"`
}

func (e *ProfileEdit) Validate(now time.Time) error {
	for _, field := range []*string{&e.Name, e.Church, e.District} {
		if field == nil {
			continue
		}
		*field = strings.TrimSpace(*field)
		if utf8.RuneCountInString(*field) > 120 || strings.ContainsRune(*field, 0) {
			return Invalid
		}
	}
	if e.Name == "" {
		return Invalid
	}
	if e.BirthDate != nil && *e.BirthDate != "" {
		date, err := time.Parse(time.DateOnly, *e.BirthDate)
		if err != nil || date.Year() < 1 || date.After(now) {
			return Invalid
		}
	}
	if e.Goals != nil {
		seen := map[string]bool{}
		for _, g := range *e.Goals {
			switch g {
			case "food", "water", "sun", "exercise", "air", "rest", "balance", "faith":
			default:
				return Invalid
			}
			if seen[g] {
				return Invalid
			}
			seen[g] = true
		}
	}
	return nil
}
