package auth

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uptrace/bun"

	"example.com/app/internal/apperr"
)

func findUserByID(ctx context.Context, db bun.IDB, id int64) (User, error) {
	var u User
	err := db.NewSelect().Model(&u).Where("id = ?", id).Scan(ctx)
	return u, notFound(err)
}

func findUserByEmail(ctx context.Context, db bun.IDB, email string) (User, error) {
	var u User
	err := db.NewSelect().Model(&u).Where("email = ?", email).Scan(ctx)
	return u, notFound(err)
}

func emailTaken(ctx context.Context, db bun.IDB, email string) (bool, error) {
	return db.NewSelect().Model((*User)(nil)).Where("email = ?", email).Exists(ctx)
}

func insertUser(ctx context.Context, db bun.IDB, u *User) error {
	_, err := db.NewInsert().Model(u).Exec(ctx)
	return err
}

// notFound translates sql.ErrNoRows into apperr.ErrNotFound.
func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.ErrNotFound
	}
	return err
}
