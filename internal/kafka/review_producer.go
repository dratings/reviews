package kafka

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

const ReviewTopic = "driver.review"

type ReviewEvent struct {
	ReviewID  uuid.UUID `json:"review_id"`
	DriverID  uuid.UUID `json:"driver_id"`
	Rating    int16     `json:"rating"`
	CreatedAt time.Time `json:"created_at"`
}

type ReviewProducer struct {
	writer *kafka.Writer
}

func NewReviewProducer(brokers []string) *ReviewProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        ReviewTopic,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
	}

	return &ReviewProducer{writer: writer}
}

func (p *ReviewProducer) SendReview(ctx context.Context, event ReviewEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.DriverID.String()),
		Value: data,
	})
}

func (p *ReviewProducer) Close() error {
	return p.writer.Close()
}
