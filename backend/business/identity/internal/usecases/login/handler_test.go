package login

import (
	"bytes"
	"context"
	"testing"
	"time"

	"seven/identity/internal/domain"
)

type fake struct {
	account domain.Account
	hash    []byte
}

func (f *fake) Find(context.Context, string) (domain.Account, error) { return f.account, nil }
func (f *fake) Start(_ context.Context, _ int64, hash []byte, _ time.Time) error {
	f.hash = hash
	return nil
}
func TestLogin(t *testing.T) {
	const pw = "uma frase de teste"
	const email = "web@example.org"
	a, err := domain.NewAccount(pw, pw)
	if err != nil {
		t.Fatal(err)
	}
	a.ID = 1
	f := &fake{account: a}
	h := New(f, time.Hour)
	if _, err = h.Execute(context.Background(), email, "invalid"); err != domain.Unauthorized || f.hash != nil {
		t.Fatal("unexpected session")
	}
	token, err := h.Execute(context.Background(), email, pw)
	if err != nil || token == "" || !bytes.Equal(f.hash, domain.TokenHash(token)) {
		t.Fatal("session not saved")
	}
}
