package natsbroker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"shortener/internal/storage"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// VisitRecorder засчитывает переход в хранилище.
// чтобы не зависеть от конкретного хранилища.
type VisitRecorder interface {
	RecordVisit(code string) error
}

type Consumer struct {
	nc       *nats.Conn
	cons     jetstream.Consumer
	recorder VisitRecorder
	cc       jetstream.ConsumeContext
}

func NewConsumer(url string, recorder VisitRecorder) (*Consumer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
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
	cfg := jetstream.ConsumerConfig{
		Durable:   "stats",
		AckPolicy: jetstream.AckExplicitPolicy,
	}
	cons, err := js.CreateOrUpdateConsumer(ctx, "VISITS", cfg)
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("создание консюмера: %w", err)
	}
	return &Consumer{nc: nc, cons: cons, recorder: recorder}, nil
}

func (c *Consumer) handle(msg jetstream.Msg) {
	code := string(msg.Data())
	err := c.recorder.RecordVisit(code)

	var ackErr error
	switch {
	case err == nil:
		ackErr = msg.Ack()
	case errors.Is(err, storage.ErrNotFound):
		slog.Info("ссылка не найдена при записи перехода", "code", code)
		ackErr = msg.Term()
	default:
		slog.Warn("ошибка записи перехода", "code", code, "err", err)
		ackErr = msg.NakWithDelay(5 * time.Second)
	}

	if ackErr != nil {
		slog.Warn("не удалось отправить ответ брокеру", "code", code, "err", ackErr)
	}
}

func (c *Consumer) Start() error {
	consume, err := c.cons.Consume(c.handle)
	if err != nil {
		return fmt.Errorf("запуск чтения сообщений: %w", err)
	}
	c.cc = consume
	return nil
}

func (c *Consumer) Close() error {
	if c.cc != nil {
		c.cc.Stop()
	}

	err := c.nc.Drain()
	if err != nil {
		return fmt.Errorf("закрытие соединения NATS: %w", err)
	}
	return nil
}
