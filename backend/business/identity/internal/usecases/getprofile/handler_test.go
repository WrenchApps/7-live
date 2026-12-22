package getprofile

import (
	"bytes"
	"context"
	"seven/identity/internal/domain"
	"testing"
)

type fake struct{ hash []byte }

func (f *fake) Profile(_ context.Context, h []byte) (domain.Profile, error) {
	f.hash = h
	return domain.Profile{Name: "Ana"}, nil
}
func TestGet(t *testing.T) {
	f := &fake{}
	h := New(f)
	if _, err := h.Execute(context.Background(), ""); err != domain.Unauthorized || f.hash != nil {
		t.Fatal("missing token")
	}
	if p, err := h.Execute(context.Background(), "example"); err != nil || !bytes.Equal(f.hash, domain.TokenHash("example")) || p.Name != "Ana" {
		t.Fatal("lookup")
	}
}
