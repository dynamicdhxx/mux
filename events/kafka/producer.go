package kafka

// Producer wraps a Sarama sync producer for publishing events to Kafka.
import (
	"context"
	"fmt"
	"time"

	"github.com/Shopify/sarama"
)

// Producer wraps a Sarama sync producer.
type Producer struct {
	sp sarama.SyncProducer
}

func NewProducer(brokers []string) (*Producer, error) {
	cfg := sarama.NewConfig()
	cfg.Producer.Return.Successes = true
	cfg.Producer.Idempotent = true
	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Version = sarama.V2_5_0_0

	sp, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return nil, fmt.Errorf("create producer: %w", err)
	}
	return &Producer{sp: sp}, nil
}

// Publish sends the payload to Kafka with a nil key.
func (p *Producer) Publish(ctx context.Context, topic string, payload []byte) error {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(payload),
		Timestamp: time.Now(),
	}
	return p.publishWithCtx(ctx, msg)
}

func (p *Producer) PublishWithKey(ctx context.Context, topic string, key []byte, payload []byte) error {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.ByteEncoder(key),
		Value: sarama.ByteEncoder(payload),
		Timestamp: time.Now(),
	}
	return p.publishWithCtx(ctx, msg)
}

func (p *Producer) publishWithCtx(ctx context.Context, msg *sarama.ProducerMessage) error {
	done := make(chan error, 1)
	go func() {
		_, _, err := p.sp.SendMessage(msg)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("publish: %w", err)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Producer) Close() error {
	return p.sp.Close()
}

