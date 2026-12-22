package saveprofile

import (
	"context"
	"seven/identity/internal/domain"
	"time"
)

type Writer interface {
	SaveProfile(context.Context, []byte, domain.ProfileEdit) (domain.Profile, error)
}
type Handler struct{ writer Writer }

func New(w Writer) Handler { return Handler{w} }
func (h Handler) Execute(ctx context.Context, token string, edit domain.ProfileEdit) (domain.Profile, error) {
	if token == "" {
		return domain.Profile{}, domain.Unauthorized
	}
	if err := edit.Validate(time.Now().UTC()); err != nil {
		return domain.Profile{}, err
	}
	return h.writer.SaveProfile(ctx, domain.TokenHash(token), edit)
}
