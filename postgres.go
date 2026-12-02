package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore реализует хранилище ссылок на базе бд PostgreSQL.
type PostgresStore struct {
	pdb *pgxpool.Pool // Пул соединений для подключения к PostgreSQL.
	ttl time.Duration // Время жизни ссылки с момента последнего перехода.
	// Каждая ссылка - строка в таблице link.
}

func NewPostgresStore(ctx context.Context, connString string, ttl time.Duration) (*PostgresStore, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("создание пула postgres: %w", err)
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &PostgresStore{pdb: pool, ttl: ttl}, nil
}
