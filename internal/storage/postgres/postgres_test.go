package postgres

import (
	"context"
	"database/sql"
	"errors"
	"shortener/internal/storage"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func newTestPostgres(t *testing.T) *PostgresStore {
	t.Helper()

	ttl := 10 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	ctr, err := postgres.Run(ctx, "postgres:19",
		postgres.WithDatabase("links"),
		postgres.WithPassword("shortener"),
		postgres.WithUsername("test"),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("не удалось запустить контейнер postgres: %v", err)
	}

	connStr, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("не удалось получить строку подключения: %v", err)
	}

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		t.Fatalf("не удалось подключиться к sql базе: %v", err)
	}
	defer db.Close()
	err = goose.SetDialect("postgres")
	if err != nil {
		t.Fatalf("не удалось выбрать диалект goose: %v", err)
	}

	err = goose.Up(db, "../../../migrations")
	if err != nil {
		t.Fatalf("не удалось применить миграции: %v", err)
	}

	storage, err := NewPostgresStore(ctx, connStr, ttl)
	if err != nil {
		t.Fatalf("не удалось подключиться к postgres: %v", err)
	}

	t.Cleanup(func() {
		storage.pdb.Close()
	})

	return storage
}

func TestPostgresSaveAndGet(t *testing.T) {
	store := newTestPostgres(t)
	code := "test1"
	url := "https://go.dev"
	//нужно сначала проверить SaveNew
	save, err := store.SaveNew(code, url)
	if err != nil {
		t.Fatalf("ошибка при сохранении: %v", err)
	}
	if !save {
		t.Fatalf("ожидали true при сохранении новой записи, получили false")
	}
	//затем проверить Get
	gotURL, err := store.GetURL(code)
	if err != nil {
		t.Fatalf("ошибка при получении ссылки: %v", err)
	}
	if gotURL != url {
		t.Fatalf("ожидали URL %s, получили %s", url, gotURL)
	}
}

func TestPostgresStore_SaveNewDuplicate(t *testing.T) {
	store := newTestPostgres(t)
	code := "dup"
	urlFirst := "https://go.dev"
	urlSecond := "https://www.youtube.com"
	saveFirst, err := store.SaveNew(code, urlFirst)
	if err != nil {
		t.Fatalf("ошибка при сохранении: %v", err)
	}
	if !saveFirst {
		t.Fatalf("ожидали true при сохранении новой записи, получили false")
	}
	saveSecond, err := store.SaveNew(code, urlSecond)
	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки при дубликате, получили: %v", err)
	}
	if saveSecond {
		t.Fatalf("ожидали false при уже существующего кода, получили true")
	}
	gotUrl, err := store.GetURL(code)
	if err != nil {
		t.Fatalf("ошибка при получении ссылки: %v", err)
	}
	if gotUrl != urlFirst {
		t.Fatalf("Ожидали что первая ссылка будет %s, получили %s", urlFirst, gotUrl)
	}
}
func TestPostgresStore_GetNotFound(t *testing.T) {
	//проверить Get по несуществующему коду
	store := newTestPostgres(t)
	codeFalse := "nope"
	gotUrl, err := store.GetURL(codeFalse)
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("ожидали ошибку ErrNotFound, получили: %v", err)
	}
	if gotUrl != "" {
		t.Fatalf("ожидали пустой URL, получили: %s", gotUrl)
	}

}

func TestPostgresStore_GetAndGetStatExpired(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	store := newTestPostgres(t)
	code := "old"
	url := "https://go.dev"
	save, err := store.SaveNew(code, url)
	if err != nil {
		t.Fatalf("Ошибка при сохранении ссылки: %v", err)
	}
	if !save {
		t.Fatalf("ожидали true при сохранении новой записи, получили false")
	}
	sqlCommand := `UPDATE link
					SET last_seen = NOW() - INTERVAL '20 minutes'
					WHERE code = $1
`
	_, err = store.pdb.Exec(ctx, sqlCommand, code)
	if err != nil {
		t.Fatalf("не удалось обновить last_seen: %v", err)
	}

	_, err = store.GetURL(code)
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("ожидали ошибку ErrNotFound у Get, получили: %v", err)
	}
	_, err = store.GetLink(code)
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("ожидали ошибку ErrNotFound у GetStat, получили: %v", err)
	}

}

func TestPostgresStore_RecordVisit(t *testing.T) {
	store := newTestPostgres(t)
	code := "а"
	url := "https://go.dev"

	save, err := store.SaveNew(code, url)
	if err != nil {
		t.Fatalf("ошибка при сохранении: %v", err)
	}
	if !save {
		t.Fatalf("ожидали true при сохранении новой записи, получили false")
	}

	if err := store.RecordVisit(code); err != nil {
		t.Fatalf("ошибка при записи визита: %v", err)
	}

	stat, err := store.GetLink(code)
	if err != nil {
		t.Fatalf("ошибка при получении статистики: %v", err)
	}
	if stat.Visits != 1 {
		t.Fatalf("ожидали 1 визит, получили %d", stat.Visits)
	}
}

func TestPostgresStore_RecordVisitExpired(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	store := newTestPostgres(t)
	code := "old_visit"
	url := "https://go.dev"

	save, err := store.SaveNew(code, url)
	if err != nil {
		t.Fatalf("ошибка при сохранении ссылки: %v", err)
	}
	if !save {
		t.Fatalf("ожидали true при сохранении новой записи, получили false")
	}

	sqlCommand := `UPDATE link
					SET last_seen = NOW() - INTERVAL '20 minutes'
					WHERE code = $1`
	if _, err := store.pdb.Exec(ctx, sqlCommand, code); err != nil {
		t.Fatalf("не удалось обновить last_seen: %v", err)
	}

	err = store.RecordVisit(code)
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("ожидали ошибку ErrNotFound у RecordVisit, получили: %v", err)
	}
}
