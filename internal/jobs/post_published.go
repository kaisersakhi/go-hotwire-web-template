package jobs

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"

	"example.com/app/internal/posts"
)

// PostPublishedWorker runs after a post is published. It only logs; a real
// project would notify followers here, through a service.
type PostPublishedWorker struct {
	river.WorkerDefaults[posts.PublishedArgs]
	logger *slog.Logger
}

// Work handles one job. It must be safe to run more than once.
func (w *PostPublishedWorker) Work(ctx context.Context, job *river.Job[posts.PublishedArgs]) error {
	w.logger.InfoContext(ctx, "post published", "post_id", job.Args.PostID)
	return nil
}
