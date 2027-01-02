package natsbroker

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type Publisher struct {
	nc *nats.Conn
	js jetstream.JetStream
}

func NewPublisher(url string) (*Publisher, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("подключение к NATS: %w", err)
	}
	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("подключение к JetStream: %w", err)
	}
	cfg := jetstream.StreamConfig{
		Name:     "VISITS",
		Subjects: []string{"visits.>"},
	}
	_, err = js.CreateOrUpdateStream(ctx, cfg)
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("создание стрима VISITS: %w", err)
	}
	return &Publisher{nc: nc, js: js}, nil
}

// PublishVisit публикует событие о переходе по коду в тему visits.<code> и ждёт подтверждения от stream.
func (p *Publisher) PublishVisit(code string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	subject := "visits." + code
	_, err := p.js.Publish(ctx, subject, []byte(code))
	if err != nil {
		return fmt.Errorf("публикация события перехода для %s: %w", code, err)
	}
	return nil
}

func (p *Publisher) Close() {
	p.nc.Close()
}
