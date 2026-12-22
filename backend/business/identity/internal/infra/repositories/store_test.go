package repositories_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	_ "github.com/lib/pq"
	"os"
	"seven/identity/internal/domain"
	"seven/identity/internal/infra/repositories"
	"seven/identity/internal/usecases/login"
	"seven/identity/internal/usecases/logout"
	"seven/identity/internal/usecases/register"
	"seven/identity/internal/usecases/session"
	"strings"
	"testing"
	"time"
)

func TestConcurrentRegistrationAndSession(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires TEST_DATABASE_URL")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	s := repositories.Store{DB: db}
	email := strings.ToLower(rand.Text()) + "@example.org"
	defer db.Exec("DELETE FROM accounts WHERE email=$1", email)
	const pw = "test registration"
	results := make(chan error, 10)
	for i := range 10 {
		e := email
		if i%2 == 0 {
			e = " " + strings.ToUpper(e) + " "
		}
		go func() { results <- register.New(s).Execute(ctx, e, pw, pw) }()
	}
	for range 10 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM accounts WHERE email=$1", email).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	l := login.New(s, time.Hour)
	for _, e := range []string{email, "other" + email} {
		if _, err := l.Execute(ctx, e, "wrong"); err != domain.Unauthorized {
			t.Fatal(err)
		}
	}
	token, err := l.Execute(ctx, email, pw)
	if err != nil {
		t.Fatal(err)
	}
	check := session.New(s)
	if current, err := check.Execute(ctx, token); err != nil || current.Email != email {
		t.Fatal(err)
	}
	if err := logout.New(s).Execute(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := check.Execute(ctx, token); err != domain.Unauthorized {
		t.Fatal("revocation")
	}
	expired, err := login.New(s, -time.Hour).Execute(ctx, email, pw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := check.Execute(ctx, expired); err != domain.Unauthorized {
		t.Fatal("expiry")
	}
	if err := logout.New(s).Execute(ctx, expired); err != domain.Unauthorized {
		t.Fatal("expired write")
	}
}
