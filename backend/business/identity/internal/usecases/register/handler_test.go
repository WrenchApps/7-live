package register

import (
	"context"
	"seven/identity/internal/domain"
	"testing"
)

type fake struct{ saved string }

func (f *fake) Create(_ context.Context, e string, a domain.Account) error { f.saved = e; return nil }
func TestRegister(t *testing.T) {
	f := &fake{}
	h := New(f)
	ctx := context.Background()
	const password = "testes de cadastro"
	if h.Execute(ctx, "a@example.org", password, "x") != domain.Invalid || f.saved != "" {
		t.Fatal("unexpected write")
	}
	if h.Execute(ctx, " A@example.org ", password, password) != nil || f.saved != "a@example.org" {
		t.Fatal("registration")
	}
}
