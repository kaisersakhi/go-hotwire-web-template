package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"example.com/app/internal/apperr"
)

// MinPasswordLength is the shortest password SignUp accepts.
const MinPasswordLength = 12

// ErrInvalidCredentials means the email and password do not match a user.
// It deliberately does not say which of the two was wrong.
var ErrInvalidCredentials = errors.New("invalid email or password")

// Service signs users up and authenticates them.
type Service struct {
	db  *bun.DB
	now func() time.Time
}

// NewService returns a Service backed by db.
func NewService(db *bun.DB) *Service {
	return &Service{
		db:  db,
		now: func() time.Time { return time.Now().UTC() },
	}
}

// SignUpInput is the data needed to create an account.
type SignUpInput struct {
	Email    string
	Password string
}

// Validate checks the input's shape. It does not check whether the email
// is already taken; SignUp does that.
func (in SignUpInput) Validate() error {
	errs := apperr.ValidationErrors{}
	if _, err := mail.ParseAddress(in.Email); err != nil {
		errs["email"] = "is not a valid email address"
	}
	if len(in.Password) < MinPasswordLength {
		errs["password"] = fmt.Sprintf("must be at least %d characters", MinPasswordLength)
	}
	return errs.Err()
}

// SignUp creates a user. It returns apperr.ValidationErrors when the input
// is invalid or the email is taken.
func (s *Service) SignUp(ctx context.Context, in SignUpInput) (User, error) {
	in.Email = normalizeEmail(in.Email)
	if err := in.Validate(); err != nil {
		return User{}, err
	}

	taken, err := emailTaken(ctx, s.db, in.Email)
	if err != nil {
		return User{}, fmt.Errorf("sign up: %w", err)
	}
	if taken {
		return User{}, apperr.ValidationErrors{"email": "is already registered"}
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		return User{}, fmt.Errorf("sign up: %w", err)
	}

	now := s.now()
	u := User{Email: in.Email, PasswordHash: hash, CreatedAt: now, UpdatedAt: now}
	if err := insertUser(ctx, s.db, &u); err != nil {
		return User{}, fmt.Errorf("sign up: %w", err)
	}
	return u, nil
}

// Authenticate returns the user with the given email and password, or
// ErrInvalidCredentials.
func (s *Service) Authenticate(ctx context.Context, email, password string) (User, error) {
	u, err := findUserByEmail(ctx, s.db, normalizeEmail(email))
	if errors.Is(err, apperr.ErrNotFound) {
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, fmt.Errorf("authenticate: %w", err)
	}

	ok, err := CheckPassword(password, u.PasswordHash)
	if err != nil {
		return User{}, fmt.Errorf("authenticate user %d: %w", u.ID, err)
	}
	if !ok {
		return User{}, ErrInvalidCredentials
	}
	return u, nil
}

// Find returns the user with the given ID, or apperr.ErrNotFound.
func (s *Service) Find(ctx context.Context, id int64) (User, error) {
	return findUserByID(ctx, s.db, id)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
