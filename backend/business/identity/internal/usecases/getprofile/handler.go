package getprofile

import (
	"context"
	"seven/identity/internal/domain"
)

type Reader interface {
	Profile(context.Context, []byte) (domain.Profile, error)
}
type Handler struct{ reader Reader }

func New(r Reader) Handler { return Handler{r} }
func (h Handler) Execute(ctx context.Context, token string) (domain.Profile, error) {
	if token == "" {
		return domain.Profile{}, domain.Unauthorized
	}
	return h.reader.Profile(ctx, domain.TokenHash(token))
}
