package register

import (
	"context"
	"seven/identity/internal/domain"
)

type Accounts interface {
	Create(context.Context, string, domain.Account) error
}
type Handler struct{ accounts Accounts }

func New(a Accounts) Handler { return Handler{a} }
func (h Handler) Execute(ctx context.Context, email, password, confirmation string) error {
	e, err := domain.Email(email)
	if err != nil {
		return err
	}
	a, err := domain.NewAccount(password, confirmation)
	if err != nil {
		return err
	}
	return h.accounts.Create(ctx, e, a)
}
