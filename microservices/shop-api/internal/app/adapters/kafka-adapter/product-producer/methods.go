package product_producer

import (
	"context"
	"fmt"
	"shop/internal/app/domain"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

func (p *ProductProducer) SendProduct(ctx context.Context, data domain.Product) error {
	payload, err := p.serializer.Serialize(p.topic, data)
	if err != nil {
		return fmt.Errorf("serialize product %s: %w", data.ProductID, err)
	}

	p.logger.InfoContext(ctx, "send product to Kafka", "topic", p.topic, "product_id", data.ProductID)
	return p.producer.Produce(ctx, &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &p.topic,
			Partition: kafka.PartitionAny,
		},
		Key:   []byte(data.Key()),
		Value: payload,
	})
}
