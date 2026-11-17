package posts

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/uptrace/bun"

	"example.com/app/internal/apperr"
	"example.com/app/internal/auth"
)

// Enqueuer inserts background jobs inside a database transaction.
// *river.Client[*sql.Tx] satisfies it.
type Enqueuer interface {
	InsertTx(ctx context.Context, tx *sql.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error)
}

// Service holds the business rules for posts. Every method that acts on
// behalf of a user takes that user and enforces the policies in policy.go.
type Service struct {
	db   *bun.DB
	jobs Enqueuer
	now  func() time.Time
}

// NewService returns a Service backed by db that enqueues jobs with jobs.
func NewService(db *bun.DB, jobs Enqueuer) *Service {
	return &Service{
		db:   db,
		jobs: jobs,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

// List returns the posts actor may see: every published post plus actor's
// own drafts, newest first.
func (s *Service) List(ctx context.Context, actor auth.User) ([]Post, error) {
	posts, err := listVisible(ctx, s.db, actor.ID)
	if err != nil {
		return nil, fmt.Errorf("list posts: %w", err)
	}
	return posts, nil
}

// Get returns the post with the given ID. It returns apperr.ErrNotFound when
// the post does not exist or actor may not see it, so drafts stay hidden.
func (s *Service) Get(ctx context.Context, actor auth.User, id int64) (Post, error) {
	return s.find(ctx, s.db, actor, id)
}

// GetForEdit returns the post with the given ID if actor may edit it, and
// apperr.ErrForbidden otherwise. Use it to show an edit form.
func (s *Service) GetForEdit(ctx context.Context, actor auth.User, id int64) (Post, error) {
	p, err := s.find(ctx, s.db, actor, id)
	if err != nil {
		return Post{}, err
	}
	if !CanEdit(actor, p) {
		return Post{}, apperr.ErrForbidden
	}
	return p, nil
}

// Create saves a new draft written by actor.
func (s *Service) Create(ctx context.Context, actor auth.User, in Input) (Post, error) {
	if !CanCreate(actor) {
		return Post{}, apperr.ErrForbidden
	}
	if err := in.Validate(); err != nil {
		return Post{}, err
	}

	now := s.now()
	p := Post{
		AuthorID:  actor.ID,
		Title:     in.Title,
		Body:      in.Body,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := insertPost(ctx, s.db, &p); err != nil {
		return Post{}, fmt.Errorf("create post: %w", err)
	}
	return p, nil
}

// Update changes the title and body of the post with the given ID.
func (s *Service) Update(ctx context.Context, actor auth.User, id int64, in Input) (Post, error) {
	p, err := s.find(ctx, s.db, actor, id)
	if err != nil {
		return Post{}, err
	}
	if !CanEdit(actor, p) {
		return Post{}, apperr.ErrForbidden
	}
	if err := in.Validate(); err != nil {
		return Post{}, err
	}

	p.Title, p.Body, p.UpdatedAt = in.Title, in.Body, s.now()
	if err := updatePost(ctx, s.db, &p); err != nil {
		return Post{}, fmt.Errorf("update post %d: %w", id, err)
	}
	return p, nil
}

// Delete removes the post with the given ID.
func (s *Service) Delete(ctx context.Context, actor auth.User, id int64) error {
	p, err := s.find(ctx, s.db, actor, id)
	if err != nil {
		return err
	}
	if !CanDelete(actor, p) {
		return apperr.ErrForbidden
	}
	if err := deletePost(ctx, s.db, p.ID); err != nil {
		return fmt.Errorf("delete post %d: %w", id, err)
	}
	return nil
}

// Publish publishes the post with the given ID and enqueues a
// PublishedArgs job in the same transaction, so the job exists if and only
// if the post was published.
func (s *Service) Publish(ctx context.Context, actor auth.User, id int64) (Post, error) {
	var p Post
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var err error
		p, err = s.find(ctx, tx, actor, id)
		if err != nil {
			return err
		}
		if !CanPublish(actor, p) {
			return apperr.ErrForbidden
		}

		p.PublishedAt = s.now()
		p.UpdatedAt = p.PublishedAt
		if err := updatePost(ctx, tx, &p); err != nil {
			return fmt.Errorf("publish post %d: %w", id, err)
		}

		if _, err := s.jobs.InsertTx(ctx, tx.Tx, PublishedArgs{PostID: p.ID}, nil); err != nil {
			return fmt.Errorf("enqueue published job for post %d: %w", id, err)
		}

		return nil
	})
	return p, err
}

// find loads a post and hides it behind apperr.ErrNotFound when actor may
// not see it.
func (s *Service) find(ctx context.Context, db bun.IDB, actor auth.User, id int64) (Post, error) {
	p, err := findPost(ctx, db, id)
	if err != nil {
		return Post{}, err
	}
	if !CanView(actor, p) {
		return Post{}, apperr.ErrNotFound
	}
	return p, nil
}
