package controllers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"seven/habits/internal/domain"
	"seven/habits/internal/usecases"
	"time"
)

type Sessions interface {
	Owner(context.Context, string) (int64, error)
}
type API struct {
	Sessions Sessions
	Today    usecases.Today
	History  usecases.History
	Create   usecases.Create
	Record   usecases.Record
	Target   usecases.ChangeTarget
	Archive  usecases.Archive
}
type Calendar struct {
	Zone string `json:"zone"`
}
type Mutation struct {
	Calendar
	Date string `json:"date"`
}
type Item struct {
	Mutation
	ID int64 `json:"id"`
}

func (a API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	day, err := a.execute(w, r)
	if err == nil {
		json.NewEncoder(w).Encode(day)
		return
	}
	status := map[error]int{domain.Invalid: 400, domain.Unauthorized: 401, domain.Missing: 404, domain.Conflict: 409}[err]
	if status == 0 {
		status = 500
	}
	w.WriteHeader(status)
	io.WriteString(w, "{}")
}
func (a API) execute(w http.ResponseWriter, r *http.Request) (any, error) {
	var empty any
	if r.Method != "POST" {
		return empty, domain.Missing
	}
	cookie, err := r.Cookie("seven_session")
	if err != nil || cookie.Value == "" {
		return empty, domain.Unauthorized
	}
	ctx := r.Context()
	owner, err := a.Sessions.Owner(ctx, cookie.Value)
	if err != nil {
		return empty, err
	}

	var read Calendar
	var history struct {
		Calendar
		Period, Anchor, Pillar string
	}
	var create struct {
		Mutation
		domain.Goal
	}
	var record struct {
		Item
		Total *int32 `json:"total"`
	}
	var target struct {
		Item
		Target int32 `json:"target"`
	}
	var archive Item
	var input any
	var cal *Calendar
	var edit *Mutation
	switch r.URL.Path {
	case "/history":
		input = &history
		cal = &history.Calendar
	case "/today":
		input = &read
		cal = &read
	case "/create":
		input = &create
		edit = &create.Mutation
	case "/record":
		input = &record
		edit = &record.Mutation
	case "/target":
		input = &target
		edit = &target.Mutation
	case "/archive":
		input = &archive
		edit = &archive.Mutation
	default:
		return empty, domain.Missing
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if dec.Decode(input) != nil || dec.Decode(&struct{}{}) != io.EOF {
		return empty, domain.Invalid
	}
	if edit != nil {
		cal = &edit.Calendar
	}
	date, err := domain.LocalDate(time.Now(), cal.Zone)
	if err != nil {
		return empty, err
	}
	if edit != nil && edit.Date != date {
		return empty, domain.Conflict
	}
	switch r.URL.Path {
	case "/history":
		return a.History.Execute(ctx, owner, date, history.Anchor, history.Period, history.Pillar)
	case "/create":
		err = a.Create.Execute(ctx, owner, date, create.Goal)
	case "/record":
		err = a.Record.Execute(ctx, owner, date, record.ID, record.Total)
	case "/target":
		err = a.Target.Execute(ctx, owner, date, target.ID, target.Target)
	case "/archive":
		err = a.Archive.Execute(ctx, owner, date, archive.ID)
	}
	if err != nil {
		return empty, err
	}
	return a.Today.Execute(ctx, owner, date)
}
