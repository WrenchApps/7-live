package logout

import (
	"bytes"
	"context"
	"testing"

	"seven/identity/internal/domain"
)

type fake struct{ hash []byte }

func (f *fake) End(_ context.Context, h []byte) error { f.hash = h; return nil }
func TestToken(t *testing.T) {
	f := &fake{}
	h := New(f)
	if err := h.Execute(context.Background(), ""); err != domain.Unauthorized || f.hash != nil {
		t.Fatal("empty session")
	}
	if err := h.Execute(context.Background(), "example"); err != nil || !bytes.Equal(f.hash, domain.TokenHash("example")) {
		t.Fatal("session hash")
	}
}
