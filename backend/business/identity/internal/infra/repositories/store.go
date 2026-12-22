package repositories

import (
	"context"
	"database/sql"
	"seven/identity/internal/domain"
	"time"
)

type Store struct{ DB *sql.DB }

func (s Store) Create(ctx context.Context, email string, a domain.Account) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO accounts(email,salt,digest) VALUES($1,$2,$3) ON CONFLICT(email) DO NOTHING", email, a.Salt, a.Digest)
	return err
}
func (s Store) Find(ctx context.Context, email string) (domain.Account, error) {
	var a domain.Account
	err := s.DB.QueryRowContext(ctx, "SELECT id,salt,digest FROM accounts WHERE email=$1", email).Scan(&a.ID, &a.Salt, &a.Digest)
	if err == sql.ErrNoRows {
		return domain.Account{}, nil
	}
	return a, err
}
func (s Store) Start(ctx context.Context, id int64, hash []byte, end time.Time) error {
	_, err := s.DB.ExecContext(ctx, "WITH expired AS (DELETE FROM sessions WHERE expires_at<=now()) INSERT INTO sessions(account_id,token_hash,expires_at) VALUES($1,$2,$3)", id, hash, end)
	return err
}
func (s Store) Current(ctx context.Context, hash []byte) (domain.Session, error) {
	var sess domain.Session
	err := s.DB.QueryRowContext(ctx, "SELECT email,expires_at FROM sessions JOIN accounts ON accounts.id=account_id WHERE token_hash=$1 AND expires_at>now()", hash).Scan(&sess.Email, &sess.ExpiresAt)
	if err == sql.ErrNoRows {
		err = domain.Unauthorized
	}
	return sess, err
}
func (s Store) End(ctx context.Context, hash []byte) error {
	r, err := s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash=$1 AND expires_at>now()", hash)
	if err != nil {
		return err
	}
	if count, _ := r.RowsAffected(); count == 0 {
		return domain.Unauthorized
	}
	return nil
}
