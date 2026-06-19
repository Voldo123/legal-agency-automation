package queue

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

// Publisher publishes JSON bodies to pdf_tasks.
type Publisher struct {
	conn    *amqp091.Connection
	ch      *amqp091.Channel
	queue   string
	exFatal func(string, error)
}

func NewPublisher(url, queue string) (*Publisher, error) {
	conn, err := amqp091.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	_, err = ch.QueueDeclare(
		queue,
		true,
		false,
		false,
		false,
		amqp091.Table{
			"x-dead-letter-exchange":    "",
			"x-dead-letter-routing-key": "pdf_tasks_dlq",
		},
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	p := &Publisher{
		conn:  conn,
		ch:    ch,
		queue: queue,
		exFatal: func(where string, err error) {
			log.Printf("rabbitmq publisher %s: %v", where, err)
		},
	}
	return p, nil
}

func (p *Publisher) Close() {
	if p == nil {
		return
	}
	_ = p.ch.Close()
	_ = p.conn.Close()
}

func (p *Publisher) PublishPDFTask(ctx context.Context, body []byte) error {
	if p == nil {
		return fmt.Errorf("publisher nil")
	}
	return p.ch.PublishWithContext(ctx, "", p.queue, false, false, amqp091.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp091.Persistent,
		Body:         body,
		Timestamp:    time.Now(),
	})
}

// ResultsConsumer consumes pdf_results; caller provides handler.
type ResultsConsumer struct {
	url   string
	queue string
}

func NewResultsConsumer(url, queue string) *ResultsConsumer {
	return &ResultsConsumer{url: url, queue: queue}
}

func (c *ResultsConsumer) Run(ctx context.Context, handler func(ctx context.Context, body []byte) error) error {
	conn, err := amqp091.Dial(c.url)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(c.queue, true, false, false, false, nil)
	if err != nil {
		return err
	}

	msgs, err := ch.Consume(c.queue, "go-pdf-results", false, false, false, false, nil)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d, ok := <-msgs:
			if !ok {
				return fmt.Errorf("rabbitmq channel closed")
			}
			if err := handler(ctx, d.Body); err != nil {
				log.Printf("pdf_results handler: %v", err)
				_ = d.Nack(false, true)
			} else {
				_ = d.Ack(false)
			}
		}
	}
}

// EnsureDLQ declares dead-letter queue if missing (воркер/брокер могут создать отдельно).
func EnsureDLQ(url, dlq string) error {
	conn, err := amqp091.Dial(url)
	if err != nil {
		return err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	_, err = ch.QueueDeclare(dlq, true, false, false, false, nil)
	return err
}

// QueueDepth returns current message and consumer counts (passive declare).
func QueueDepth(url, queue string) (messages int, consumers int, err error) {
	conn, err := amqp091.Dial(url)
	if err != nil {
		return 0, 0, err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return 0, 0, err
	}
	defer ch.Close()
	q, err := ch.QueueDeclarePassive(queue, true, false, false, false, nil)
	if err != nil {
		return 0, 0, err
	}
	return q.Messages, q.Consumers, nil
}
