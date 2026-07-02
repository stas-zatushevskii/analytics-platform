package product_producer

import (
	"context"
	"log/slog"
	"shop/internal/app/domain"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type KafkaProducer interface {
	Produce(ctx context.Context, message *kafka.Message) error
	Flush(ctx context.Context, timeout int) error
	Close()
}

type Serializer interface {
	Serialize(topic string, msg interface{}) ([]byte, error)
}

type ProductProducer struct {
	source     chan domain.Product
	logger     *slog.Logger
	producer   KafkaProducer
	serializer Serializer
	topic      string
}

func New(logger *slog.Logger, source chan domain.Product, producer KafkaProducer, serializer Serializer, topic string) *ProductProducer {
	return &ProductProducer{
		source:     source,
		logger:     logger,
		producer:   producer,
		serializer: serializer,
		topic:      topic,
	}
}

func (p *ProductProducer) Start(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			if err := p.producer.Flush(ctx, 5); err != nil {
				p.logger.Log(ctx, slog.LevelInfo, "Failed to flush kafka messages")

			}
			p.producer.Close()
			return ctx.Err()
		case product := <-p.source:
			if err := p.SendProduct(ctx, product); err != nil {
				return err
			}
		}
	}
}
