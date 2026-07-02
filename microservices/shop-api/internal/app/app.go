package app

import (
	"context"
	"fmt"
	"log/slog"
	kafka "shop/internal/app/adapters/kafka-adapter"
	"shop/internal/app/adapters/os-signal-adapter"
	"shop/internal/app/config"
	"shop/internal/app/domain"
	product_generator "shop/internal/app/generator"
	"shop/internal/pkg/graceful"
	schema_registry "shop/internal/pkg/shema-registry"

	product_producer "shop/internal/app/adapters/kafka-adapter/product-producer"
)

type App struct {
	generator       *product_generator.Generator
	producer        *product_producer.ProductProducer
	osSignalAdapter *os_signal_adapter.OsSignalAdapter
	logger          *slog.Logger
}

func New(logger *slog.Logger) (*App, error) {
	osSignalAdapter := os_signal_adapter.New()

	// 1. load config
	cfg, err := config.LoadConfig(".")
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	// 2. create generator of data
	dataChannel := make(chan domain.Product, 100)
	generator := product_generator.New(cfg.Generator, logger, dataChannel)

	// 3. create kafka product_producer
	kafkaProducer, err := kafka.New(cfg.KafkaProducer)
	if err != nil {
		return nil, fmt.Errorf("create Kafka product_producer: %w", err)
	}

	// 4. create schema registry
	serializer, err := schema_registry.NewSerializer(cfg.SchemaRegistry)
	if err != nil {
		return nil, fmt.Errorf("create schema registry: %w", err)
	}

	// 3. create Product product_producer
	producer := product_producer.New(logger, dataChannel, kafkaProducer, serializer, cfg.KafkaProducer.Topic)
	return &App{
		generator:       generator,
		producer:        producer,
		osSignalAdapter: osSignalAdapter,
		logger:          logger,
	}, nil
}

func (app *App) Start() error {
	gr := graceful.New(
		graceful.NewProcess(app.osSignalAdapter),
		graceful.NewProcess(app.producer),
		graceful.NewProcess(app.generator),
	)
	err := gr.Start(context.Background(), app.logger)
	if err != nil {
		return err
	}

	return nil
}
