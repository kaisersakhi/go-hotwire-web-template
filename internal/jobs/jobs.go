// Package jobs holds the background workers. Job arguments live in the
// feature package that enqueues them; workers live here and call services.
package jobs

import (
	"log/slog"

	"github.com/riverqueue/river"
)

// Register adds every worker to workers. Add new workers here.
func Register(workers *river.Workers, logger *slog.Logger) {
	river.AddWorker(workers, &PostPublishedWorker{logger: logger})
}
