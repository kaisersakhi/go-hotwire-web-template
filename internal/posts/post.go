// Package posts is the example feature: users write posts as drafts and
// publish them. Copy its shape for new features.
package posts

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/uptrace/bun"

	"example.com/app/internal/apperr"
)

// MaxTitleLength is the longest title a post may have, in characters.
const MaxTitleLength = 120

// Post is a piece of writing by one author. It is a draft until published.
type Post struct {
	bun.BaseModel `bun:"table:posts"`

	ID          int64     `bun:",pk,autoincrement"`
	AuthorID    int64     `bun:",notnull"`
	Title       string    `bun:",notnull"`
	Body        string    `bun:",notnull"`
	PublishedAt time.Time `bun:",nullzero"`
	CreatedAt   time.Time `bun:",notnull"`
	UpdatedAt   time.Time `bun:",notnull"`
}

// IsPublished reports whether the post has been published.
func (p Post) IsPublished() bool {
	return !p.PublishedAt.IsZero()
}

// Input is the user-editable part of a post.
type Input struct {
	Title string
	Body  string
}

// Validate checks the input and returns apperr.ValidationErrors when it is
// invalid.
func (in Input) Validate() error {
	errs := apperr.ValidationErrors{}
	switch {
	case strings.TrimSpace(in.Title) == "":
		errs["title"] = "can't be blank"
	case utf8.RuneCountInString(in.Title) > MaxTitleLength:
		errs["title"] = "is too long"
	}
	if strings.TrimSpace(in.Body) == "" {
		errs["body"] = "can't be blank"
	}
	return errs.Err()
}

// PublishedArgs is the background job enqueued when a post is published.
// Job arguments live with the feature that enqueues them; the worker lives
// in internal/jobs.
type PublishedArgs struct {
	PostID int64 `json:"post_id"`
}

// Kind identifies the job to River. Never change it once jobs are queued.
func (PublishedArgs) Kind() string { return "post_published" }
