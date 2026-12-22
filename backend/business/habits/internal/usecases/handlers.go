package usecases

import (
	"context"
	"seven/habits/internal/domain"
)

type Reader interface {
	List(context.Context, int64, string) ([]domain.Habit, error)
}
type Today struct{ Reader Reader }

func (h Today) Execute(ctx context.Context, account int64, date string) (domain.Day, error) {
	habits, err := h.Reader.List(ctx, account, date)
	if err != nil {
		return domain.Day{}, err
	}
	return domain.Summary(date, habits), nil
}

type Creator interface {
	Create(context.Context, int64, string, domain.Goal) error
}
type Create struct{ Store Creator }

func (h Create) Execute(ctx context.Context, account int64, date string, g domain.Goal) error {
	if err := g.Validate(); err != nil {
		return err
	}
	return h.Store.Create(ctx, account, date, g)
}

type Recorder interface {
	Record(context.Context, int64, int64, string, int32) error
}
type Record struct{ Store Recorder }

func (h Record) Execute(ctx context.Context, account int64, date string, id int64, total *int32) error {
	if id <= 0 || total == nil || *total < 0 {
		return domain.Invalid
	}
	return h.Store.Record(ctx, account, id, date, *total)
}

type Editor interface {
	ChangeTarget(context.Context, int64, int64, string, int32) error
}
type ChangeTarget struct{ Store Editor }

func (h ChangeTarget) Execute(ctx context.Context, account int64, date string, id int64, target int32) error {
	if id <= 0 || target <= 0 {
		return domain.Invalid
	}
	return h.Store.ChangeTarget(ctx, account, id, date, target)
}

type Archiver interface {
	Archive(context.Context, int64, int64, string) error
}
type Archive struct{ Store Archiver }

func (h Archive) Execute(ctx context.Context, account int64, date string, id int64) error {
	if id <= 0 {
		return domain.Invalid
	}
	return h.Store.Archive(ctx, account, id, date)
}
