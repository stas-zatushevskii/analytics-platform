package main

import (
	"shop/internal/app"
	"shop/internal/pkg/logger"
)

func main() {
	l := logger.New()

	application, err := app.New(l)
	if err != nil {
		l.Error("failed to initialize application", "error", err)
		return
	}

	if err = application.Start(); err != nil {
		l.Error("failed to start app", "error", err)
		return
	}
}
