package usecases

import (
	"context"
	"seven/habits/internal/domain"
	"testing"
)

type memory struct {
	goal     domain.Goal
	total    int32
	next     int32
	archived bool
}

func (m *memory) Range(_ context.Context, _ int64, _, _ string) (domain.Calendar, error) {
	return domain.Calendar{"2026-01-02": {{Goal: m.goal, Total: m.total}}}, nil
}
func (m *memory) Create(_ context.Context, _ int64, _ string, g domain.Goal) error {
	m.goal = g
	return nil
}
func (m *memory) Record(_ context.Context, _, _ int64, _ string, n int32) error {
	m.total = n
	return nil
}
func (m *memory) ChangeTarget(_ context.Context, _, _ int64, _ string, n int32) error {
	m.next = n
	return nil
}
func (m *memory) Archive(context.Context, int64, int64, string) error { m.archived = true; return nil }

func TestHandlers(t *testing.T) {
	ctx := context.Background()
	m := &memory{}
	d := "2026-01-02"
	create, record, edit, archive, today := Create{m}, Record{m}, ChangeTarget{m}, Archive{m}, Today{m}
	if err := create.Execute(ctx, 1, d, domain.Goal{Name: " Água ", Unit: "cups", Pillar: "water", Target: 8}); err != nil || m.goal.Name != "Água" {
		t.Fatal(err)
	}
	total := int32(9)
	if err := record.Execute(ctx, 1, d, 1, &total); err != nil {
		t.Fatal(err)
	}
	negative := int32(-1)
	for _, v := range []*int32{nil, &negative} {
		if record.Execute(ctx, 1, d, 1, v) != domain.Invalid || m.total != 9 {
			t.Fatal("invalid record")
		}
	}
	if edit.Execute(ctx, 1, d, 1, 0) != domain.Invalid || m.next != 0 {
		t.Fatal("invalid target")
	}
	if edit.Execute(ctx, 1, d, 1, 10) != nil || m.next != 10 {
		t.Fatal("target")
	}
	if archive.Execute(ctx, 1, d, 1) != nil || !m.archived {
		t.Fatal("archive")
	}
	if view, err := today.Execute(ctx, 1, d); err != nil || *view.Percent != 100 {
		t.Fatal(view, err)
	}
}
