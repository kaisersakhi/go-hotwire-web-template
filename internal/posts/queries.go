package posts

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uptrace/bun"

	"example.com/app/internal/apperr"
)

// listLimit caps how many posts a list query returns. Add pagination when a
// project needs more.
const listLimit = 100

func findPost(ctx context.Context, db bun.IDB, id int64) (Post, error) {
	var p Post

	err := db.NewSelect().Model(&p).Where("id = ?", id).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return Post{}, apperr.ErrNotFound
	}
	return p, err
}

func listVisible(ctx context.Context, db bun.IDB, viewerID int64) ([]Post, error) {
	posts := []Post{}
	err := db.NewSelect().
		Model(&posts).
		Where("published_at IS NOT NULL").
		WhereOr("author_id = ?", viewerID).
		Order("created_at DESC", "id DESC").
		Limit(listLimit).
		Scan(ctx)
	return posts, err
}

func insertPost(ctx context.Context, db bun.IDB, p *Post) error {
	_, err := db.NewInsert().Model(p).Exec(ctx)
	return err
}

func updatePost(ctx context.Context, db bun.IDB, p *Post) error {
	_, err := db.NewUpdate().Model(p).WherePK().Exec(ctx)
	return err
}

func deletePost(ctx context.Context, db bun.IDB, id int64) error {
	_, err := db.NewDelete().Model((*Post)(nil)).Where("id = ?", id).Exec(ctx)
	return err
}
