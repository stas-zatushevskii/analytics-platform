package product_producer

import (
	"context"
	"log/slog"
	"os"
	"shop/internal/app/domain"
	"testing"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"golang.org/x/sync/errgroup"
)

type ProducerMock struct {
	flush chan struct{}
	close chan struct{}
}

func (p *ProducerMock) Produce(ctx context.Context, msg *kafka.Message) error {
	return nil
}

func (p *ProducerMock) Flush(ctx context.Context, timeout int) error {
	p.flush <- struct{}{}
	return nil
}

func (p *ProducerMock) Close() {
	p.close <- struct{}{}
	return
}

type SerializerMock struct {
}

func (s *SerializerMock) Serialize(topic string, msg interface{}) ([]byte, error) {
	return nil, nil
}

func TestProductProducer_Start(t *testing.T) {
	mainCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	g, gCtx := errgroup.WithContext(mainCtx)

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	source := make(chan domain.Product)

	producerKafka := &ProducerMock{
		flush: make(chan struct{}, 1),
		close: make(chan struct{}, 1),
	}

	serializer := &SerializerMock{}
	producer := New(logger, source, producerKafka, serializer, "shop.products.raw")

	g.Go(func() error {
		return producer.Start(gCtx)
	})

	g.Go(func() error {
		time.Sleep(100 * time.Millisecond)
		cancel()
		return nil
	})

	err := g.Wait()
	if err != nil && err != context.Canceled {
		t.Fatalf("unexpected error: %v", err)
	}

	select {
	case <-producerKafka.flush:
	default:
		t.Errorf("flush was not called")
	}

	select {
	case <-producerKafka.close:
	default:
		t.Errorf("close was not called")
	}
}
