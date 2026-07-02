package graceful

import (
	"context"
	"log/slog"

	"golang.org/x/sync/errgroup"
)

type graceful struct {
	processes []process
}

func New(processes ...process) *graceful {
	return &graceful{
		processes: processes,
	}
}

func (gr *graceful) Start(ctx context.Context, logger *slog.Logger) error {
	g, gCtx := errgroup.WithContext(ctx)

	for _, proc := range gr.processes {
		if proc.disabled {
			continue
		}

		f := func() error {
			err := proc.starter.Start(gCtx)
			if err != nil {
				logger.Error(err.Error())
				logger.Info("GracefulShutDown started")
			}
			return err
		}

		g.Go(f)
	}

	err := g.Wait()
	if err != nil {
		logger.Error("Application stopped with error: " + err.Error())

		return err
	}

	logger.Info("Application stopped gracefully")
	return nil
}
