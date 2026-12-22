package login

import (
	"context"
	"crypto/rand"
	"seven/identity/internal/domain"
	"time"
)

type Store interface {
	Find(context.Context, string) (domain.Account, error)
	Start(context.Context, int64, []byte, time.Time) error
}
type Handler struct {
	store Store
	ttl   time.Duration
}

func New(s Store, ttl time.Duration) Handler { return Handler{s, ttl} }
func (h Handler) Execute(ctx context.Context, email, password string) (string, error) {
	e, err := domain.Email(email)
	if err != nil {
		return "", domain.Invalid
	}
	a, err := h.store.Find(ctx, e)
	if err != nil {
		return "", err
	}
	if !a.Matches(password) {
		return "", domain.Unauthorized
	}
	token := rand.Text()
	if err = h.store.Start(ctx, a.ID, domain.TokenHash(token), time.Now().Add(h.ttl)); err != nil {
		return "", err
	}
	return token, nil
}
