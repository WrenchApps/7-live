package session

import (
	"context"
	"seven/identity/internal/domain"
)

type Sessions interface {
	Current(context.Context, []byte) (domain.Session, error)
}
type Handler struct{ sessions Sessions }

func New(s Sessions) Handler { return Handler{s} }
func (h Handler) Execute(ctx context.Context, token string) (domain.Session, error) {
	if token == "" {
		return domain.Session{}, domain.Unauthorized
	}
	return h.sessions.Current(ctx, domain.TokenHash(token))
}
