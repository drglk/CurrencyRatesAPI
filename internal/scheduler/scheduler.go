package scheduler

import (
	"context"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"
)

const pkg = "scheduler/"

type cronLogger struct {
	log *slog.Logger
}

func (c *cronLogger) Info(msg string, keysAndValues ...interface{}) {
	c.log.Info(msg, keysAndValues...)
}

func (c *cronLogger) Error(err error, msg string, keysAndValues ...interface{}) {
	c.log.Error(msg, slog.String("error", err.Error()), slog.Any("values", keysAndValues))
}

func StartDaily(ctx context.Context, log *slog.Logger, saver Saver, clk Clock) (*cron.Cron, cron.EntryID, error) {
	op := pkg + "StartDaily"

	log = log.With(slog.String("op", op))

	cronLogger := cronLogger{
		log: log,
	}

	loc := clk.Location()

	c := cron.New(
		cron.WithLocation(loc),
		cron.WithChain(
			cron.SkipIfStillRunning(&cronLogger),
			cron.Recover(&cronLogger),
		))

	var jobID cron.EntryID

	jobID, err := c.AddFunc("0 10 * * *", func() {

		today := clk.Now().In(loc)

		jobCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
		defer cancel()

		log.Info("running daily save", slog.String("day", today.Format("2006-01-02")))
		err := saver.SaveDaily(jobCtx, today)
		if err != nil {
			log.Error("failed to save daily rates", slog.String("error", err.Error()))
			return
		}

		args := []any{
			slog.String("day", today.Format("2006-01-02")),
		}

		if e := c.Entry(jobID); !e.Next.IsZero() {
			args = append(args, slog.String("next_run", e.Next.In(loc).Format(time.RFC3339)))
		}

		log.Info("daily save completed", args...)
	})

	if err != nil {
		return nil, 0, err
	}

	c.Start()

	if e := c.Entry(jobID); !e.Next.IsZero() {
		log.Info("scheduler started", slog.String("next_run", e.Next.In(loc).Format(time.RFC3339)))
	}

	go func() {
		<-ctx.Done()
		log.Info("scheduler context cancelled; stopping")
		c.Stop()
	}()

	return c, jobID, nil
}
