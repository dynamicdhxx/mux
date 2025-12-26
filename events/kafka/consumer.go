package kafka

// Consumer wraps a Sarama consumer group and optional DLQ publishing.
import (
	"context"
	"fmt"
	"log"

	"github.com/Shopify/sarama"
)

type HandlerFunc func(context.Context, []byte) error

// Consumer manages a Sarama consumer group subscription.
type Consumer struct {
	brokers []string
	groupID string
	dlq     *Producer
	dlqTopic string
}

func NewConsumer(brokers []string, groupID string) *Consumer {
	return &Consumer{
		brokers: brokers,
		groupID: groupID,
	}
}

// WithDLQ attaches a producer and topic for dead-letter publishing on handler errors.
func (c *Consumer) WithDLQ(p *Producer, topic string) *Consumer {
	c.dlq = p
	c.dlqTopic = topic
	return c
}

// Subscribe consumes a single topic and forwards messages to handler until ctx cancels.
func (c *Consumer) Subscribe(ctx context.Context, topic string, handler HandlerFunc) error {
	cfg := sarama.NewConfig()
	cfg.Consumer.Offsets.Initial = sarama.OffsetNewest
	cfg.Version = sarama.V2_5_0_0

	group, err := sarama.NewConsumerGroup(c.brokers, c.groupID, cfg)
	if err != nil {
		return fmt.Errorf("create consumer group: %w", err)
	}
	defer group.Close()

	consumer := &groupHandler{handler: handler, consumer: c}
	go func() {
		for err := range group.Errors() {
			log.Printf("kafka consumer error: %v", err)
		}
	}()

	for {
		if err := group.Consume(ctx, []string{topic}, consumer); err != nil {
			return fmt.Errorf("consume: %w", err)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

type groupHandler struct {
	handler  HandlerFunc
	consumer *Consumer
}

func (g *groupHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (g *groupHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (g *groupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		if err := g.handler(session.Context(), msg.Value); err != nil {
			log.Printf("handler error: %v", err)
			if g.consumer.dlq != nil && g.consumer.dlqTopic != "" {
				_ = g.consumer.dlq.Publish(session.Context(), g.consumer.dlqTopic, msg.Value)
			}
			continue
		}
		session.MarkMessage(msg, "")
	}
	return nil
}

