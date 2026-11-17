package auth_test

import (
	"errors"
	"testing"

	"example.com/app/internal/apperr"
	"example.com/app/internal/auth"
	"example.com/app/internal/testdb"
)

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := auth.HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		password string
		want     bool
	}{
		{"correct horse battery", true},
		{"wrong password here", false},
	} {
		got, err := auth.CheckPassword(tt.password, hash)
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("CheckPassword(%q) = %v, want %v", tt.password, got, tt.want)
		}
	}
}

func TestSignUpAndAuthenticate(t *testing.T) {
	svc := auth.NewService(testdb.New(t))
	ctx := t.Context()

	u, err := svc.SignUp(ctx, auth.SignUpInput{Email: " Ada@Example.com ", Password: "correct horse battery"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "ada@example.com" {
		t.Errorf("email = %q, want it normalized", u.Email)
	}

	_, err = svc.SignUp(ctx, auth.SignUpInput{Email: "ada@example.com", Password: "another long password"})
	if verrs, ok := errors.AsType[apperr.ValidationErrors](err); !ok || verrs["email"] == "" {
		t.Errorf("duplicate sign-up: got %v, want an email validation error", err)
	}

	if _, err := svc.Authenticate(ctx, "ADA@example.com", "correct horse battery"); err != nil {
		t.Errorf("authenticate: %v", err)
	}
	if _, err := svc.Authenticate(ctx, "ada@example.com", "wrong"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("wrong password: got %v, want ErrInvalidCredentials", err)
	}
	if _, err := svc.Authenticate(ctx, "nobody@example.com", "x"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("unknown email: got %v, want ErrInvalidCredentials", err)
	}
}
