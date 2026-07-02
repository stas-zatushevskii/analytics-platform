package generator

import (
	"log/slog"
	"os"
	"shop/internal/app/domain"
	"time"
)

type Config struct {
	DataSource      string        `mapstructure:"data_source"`
	GenerationSpeed time.Duration `mapstructure:"generation_speed"`
}

type Generator struct {
	config Config
	file   *os.File
	logger *slog.Logger
	out    chan domain.Product
}

func New(config Config, logger *slog.Logger, out chan domain.Product) *Generator {
	return &Generator{
		config: config,
		logger: logger,
		out:    out,
	}
}
