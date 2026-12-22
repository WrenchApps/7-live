package logout

import (
	"context"
	"seven/identity/internal/domain"
)

type Sessions interface {
	End(context.Context, []byte) error
}
type Handler struct{ sessions Sessions }

func New(s Sessions) Handler { return Handler{s} }
func (h Handler) Execute(ctx context.Context, token string) error {
	if token == "" {
		return domain.Unauthorized
	}
	return h.sessions.End(ctx, domain.TokenHash(token))
}
