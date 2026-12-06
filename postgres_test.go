package main

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func newTestPostgres(t *testing.T) *PostgresStore {
	t.Helper()

	ttl := 10 * time.Minute
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL не задан, пропускаю тест Postgres")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	storage, err := NewPostgresStore(ctx, url, ttl)
	if err != nil {
		t.Fatalf("не удалось подключиться к postgres: %v", err)
	}
	sqlCommand := `
		TRUNCATE link;
`
	t.Cleanup(func() {
		storage.pdb.Close()
	})
	_, err = storage.pdb.Exec(ctx, sqlCommand)
	if err != nil {
		t.Fatalf("не удалось очистить таблицу link: %v", err)
	}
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
	gotURL, err := store.Get(code)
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
	gotUrl, err := store.Get(code)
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
	gotUrl, err := store.Get(codeFalse)
	if !errors.Is(err, ErrNotFound) {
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

	_, err = store.Get(code)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидали ошибку ErrNotFound у Get, получили: %v", err)
	}
	_, err = store.GetStat(code)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидали ошибку ErrNotFound у GetStat, получили: %v", err)
	}

}
