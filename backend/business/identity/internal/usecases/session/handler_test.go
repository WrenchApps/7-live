package session

import (
	"bytes"
	"context"
	"testing"

	"seven/identity/internal/domain"
)

type fake struct{ hash []byte }

func (f *fake) Current(_ context.Context, h []byte) (domain.Session, error) {
	f.hash = h
	return domain.Session{}, nil
}
func TestToken(t *testing.T) {
	f := &fake{}
	h := New(f)
	if _, err := h.Execute(context.Background(), ""); err != domain.Unauthorized || f.hash != nil {
		t.Fatal("empty session")
	}
	if _, err := h.Execute(context.Background(), "example"); err != nil || !bytes.Equal(f.hash, domain.TokenHash("example")) {
		t.Fatal("session hash")
	}
}
