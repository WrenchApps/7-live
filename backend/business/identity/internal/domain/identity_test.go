package domain

import "testing"

func TestIdentity(t *testing.T) {
	email, err := Email(" TEST@Example.org ")
	if err != nil || email != "test@example.org" {
		t.Fatal(email, err)
	}
	for _, bad := range []string{"bad", "a@", "a..b@test.org", "x@-bad.org"} {
		if _, err := Email(bad); err != Invalid {
			t.Fatal(bad)
		}
	}
	const p = "apenas para testes"
	if _, err := NewAccount(p, p+"x"); err != Invalid {
		t.Fatal("confirmation")
	}
	if _, err := NewAccount("short", "short"); err != Invalid {
		t.Fatal("length")
	}
	a, err := NewAccount(p, p)
	if err != nil {
		t.Fatal(err)
	}
	a.ID = 1
	if !a.Matches(p) || a.Matches(p+"x") {
		t.Fatal("password mismatch")
	}
}
