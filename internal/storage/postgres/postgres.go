package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"shortener/internal/domain"
	"shortener/internal/storage"
	"time"

	"github.com/jackc/pgx/v5"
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
func (p *PostgresStore) SaveNew(code, url string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	sqlCommand := `
		INSERT INTO link (code, url, visits, created_at, last_seen)
		VALUES ($1, $2, 0, NOW(), NOW())
		ON CONFLICT (code) DO NOTHING
	`
	res, err := p.pdb.Exec(ctx, sqlCommand, code, url)
	if err != nil {
		return false, err
	}
	if res.RowsAffected() == 0 {
		return false, nil
	}

	return true, nil
}

func (p *PostgresStore) GetURL(code string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	sqlCommand := `
		UPDATE link 
		SET visits = visits + 1, last_seen = NOW() 
		WHERE code = $1 AND last_seen >= $2
		RETURNING url
`
	var url string
	err := p.pdb.QueryRow(ctx, sqlCommand, code, time.Now().Add(-p.ttl)).Scan(&url)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", storage.ErrNotFound
		}
		return "", err
	}
	return url, nil
}

func (p *PostgresStore) GetLink(code string) (domain.Link, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	sqlCommand := `
		SELECT url, visits, created_at, last_seen
		FROM link
		WHERE code = $1 AND last_seen >= $2
`
	var stat domain.Link
	err := p.pdb.QueryRow(ctx, sqlCommand, code, time.Now().Add(-p.ttl)).Scan(
		&stat.URL,
		&stat.Visits,
		&stat.CreatedAt,
		&stat.LastSeen,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Link{}, storage.ErrNotFound
		}
		return domain.Link{}, err
	}
	return stat, nil
}

func (p *PostgresStore) staleCrone() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := p.pdb.Exec(ctx, "DELETE FROM link WHERE last_seen < $1", time.Now().Add(-p.ttl))
	if err != nil {
		slog.Error("ошибка при очистке неиспользуемых ссылок в postgres", "err", err)
		return
	}
	countDeleted := res.RowsAffected()
	if countDeleted > 0 {
		slog.Info("уборка: удалены неиспользуемые ссылки", "deleted", countDeleted)
	}
}

func (p *PostgresStore) Croner(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		p.staleCrone()
	}
}

func (p *PostgresStore) RecordVisit(code string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	sqlCommand := ` UPDATE link
					SET visits = visits + 1, last_seen = now()
					WHERE code = $1 AND last_seen >= $2 `
	res, err := p.pdb.Exec(ctx, sqlCommand, code, time.Now().Add(-p.ttl))
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}
