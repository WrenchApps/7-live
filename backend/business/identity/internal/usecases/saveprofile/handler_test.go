package saveprofile

import (
	"context"
	"seven/identity/internal/domain"
	"testing"
)

type fake struct{ writes int }

func (f *fake) SaveProfile(_ context.Context, _ []byte, e domain.ProfileEdit) (domain.Profile, error) {
	f.writes++
	return domain.Profile{Name: e.Name}, nil
}
func TestSave(t *testing.T) {
	f := &fake{}
	h := New(f)
	e := domain.ProfileEdit{Name: "   "}
	ctx := context.Background()
	if _, err := h.Execute(ctx, "example", e); err != domain.Invalid {
		t.Fatal(err)
	}
	e.Name = " Ana "
	if _, err := h.Execute(ctx, "", e); err != domain.Unauthorized || f.writes != 0 {
		t.Fatal("unauthorized write")
	}
	if p, err := h.Execute(ctx, "example", e); err != nil || p.Name != "Ana" || f.writes != 1 {
		t.Fatal("save")
	}
}
