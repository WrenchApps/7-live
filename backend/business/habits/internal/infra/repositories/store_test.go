package repositories_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	_ "github.com/lib/pq"
	"os"
	"seven/habits/internal/domain"
	"seven/habits/internal/infra/repositories"
	"seven/habits/internal/usecases"
	"testing"
)

func TestRoutine(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires TEST_DATABASE_URL")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var owner int64
	err = db.QueryRow("INSERT INTO accounts(email,salt,digest) VALUES($1,'','') RETURNING id", rand.Text()+"@example.org").Scan(&owner)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DELETE FROM accounts WHERE id=$1", owner)
	s := repositories.Store{DB: db}
	ctx := context.Background()
	const today = "2026-12-31"
	const tomorrow = "2027-01-01"
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	list := func(date string) domain.Day {
		d, err := (usecases.Today{Reader: s}).Execute(ctx, owner, date)
		must(err)
		return d
	}
	create := usecases.Create{Store: s}
	must(create.Execute(ctx, owner, today, domain.Goal{Name: "Água", Pillar: "water", Unit: "cups", Target: 8}))
	must(create.Execute(ctx, owner, today, domain.Goal{Name: "Oração", Pillar: "faith", Unit: "check", Target: 1}))
	day := list(today)
	water, prayer := day.Habits[0].ID, day.Habits[1].ID
	if len(list("2026-12-30").Habits) != 0 {
		t.Fatal("before creation")
	}
	if err := s.Record(ctx, owner+1, water, today, 1); err != domain.Missing {
		t.Fatal("other owner", err)
	}
	if err := s.Record(ctx, owner, prayer, today, 2); err != domain.Invalid {
		t.Fatal("invalid mark")
	}
	must(s.Record(ctx, owner, water, today, 5))
	must(s.Record(ctx, owner, prayer, today, 1))
	if *list(today).Percent != 50 {
		t.Fatal("partial")
	}
	for range 10 {
		must(s.Record(ctx, owner, water, today, 8))
	}
	if d := list(today); len(d.Habits) != 2 || d.Habits[0].Total != 8 || *d.Percent != 100 {
		t.Fatal(d)
	}
	must(s.Record(ctx, owner, prayer, today, 0))
	if *list(today).Percent != 50 {
		t.Fatal("correction")
	}
	must(s.ChangeTarget(ctx, owner, water, today, 9))
	must(s.ChangeTarget(ctx, owner, water, today, 10))
	must(s.Archive(ctx, owner, prayer, today))
	if d := list(tomorrow); len(d.Habits) != 1 || d.Habits[0].Target != 10 || d.Habits[0].Total != 0 {
		t.Fatal(d)
	}
	if err := s.Record(ctx, owner, prayer, tomorrow, 1); err != domain.Missing {
		t.Fatal("archived")
	}
	must(s.Record(ctx, owner, water, tomorrow, 11))
	history := usecases.History{Reader: s}
	report, err := history.Execute(ctx, owner, tomorrow, "", "week", "water")
	must(err)
	if report.Current.Planned != 2 || report.Current.Completed != 2 || report.Streak != 1 ||
		report.Days[3].Habits[0].Target != 8 || report.Days[4].Habits[0].Target != 10 {
		t.Fatal(report)
	}
	other, err := history.Execute(ctx, -1, tomorrow, "", "week", "")
	must(err)
	if other.Current.Planned != 0 || other.Streak != 0 {
		t.Fatal(other)
	}
	if d := list(today); d.Habits[0].Target != 8 || d.Habits[0].Total != 8 || !d.Habits[1].ArchiveTomorrow || *d.Percent != 50 {
		t.Fatal(d)
	}
}
