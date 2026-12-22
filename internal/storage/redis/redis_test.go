package redis

import (
	"context"
	"errors"
	"fmt"
	"shortener/internal/storage"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	redistest "github.com/testcontainers/testcontainers-go/modules/redis"
)

func newTestStore(t *testing.T, ttl time.Duration) *RedisStore {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	ctr, err := redistest.Run(ctx, "redis:7")
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("не удалось запустить контейнер к redis: %v", err)
	}
	endpoint, err := ctr.Endpoint(ctx, "")
	if err != nil {
		t.Fatalf("не удалось получить endpoint: %v", err)
	}
	store := NewRedisStore(endpoint, ttl)
	t.Cleanup(func() {
		store.rdb.Close()
	})
	return store
}

func TestSaveAndGet(t *testing.T) {
	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)

	code := "test1"
	url := "https://go.dev"
	save, err := store.SaveNew(code, url)
	if err != nil {
		t.Fatalf("ошибка при сохранении: %v", err)
	}
	if !save {
		t.Fatalf("ожидали true при сохранении новой записи, получили false")
	}
	gotURL, err := store.GetURL(code)
	if err != nil {
		t.Fatalf("ошибка при получении ссылки: %v", err)
	}
	if gotURL != url {
		t.Fatalf("ожидали URL %s, получили %s", url, gotURL)
	}
}

func TestSaveNewDuplicate(t *testing.T) {
	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)
	code := "a"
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
	gotURL, err := store.GetURL(code)
	if err != nil {
		t.Fatalf("ошибка при получении ссылки: %v", err)
	}
	if gotURL != urlFirst {
		t.Fatalf("Ожидали что первая ссылка будет %s, получили %s", urlFirst, gotURL)
	}
}

func TestSaveNewSetsTTL(t *testing.T) {
	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)

	code := "test1"
	url := "https://go.dev"

	_, err := store.SaveNew(code, url)
	if err != nil {
		t.Fatalf("не удалось сохранить код: %v", err)
	}

	remaining, err := store.rdb.TTL(context.Background(), linkKey(code)).Result()
	if err != nil {
		t.Fatalf("не удалось получить TTL: %v", err)
	}
	if remaining <= 0 {
		t.Fatalf("ожидали положительный ttl, получили %v", remaining)
	}
	if remaining > ttl {
		t.Fatalf("ожидали что remaining будет не больше %v, получили %v", ttl, remaining)
	}
}

func TestClosedClient(t *testing.T) {
	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)

	_, err := store.SaveNew("abc", "https://go.dev")
	if err != nil {
		t.Fatalf("не удалось сохранить код: %v", err)
	}

	if err := store.rdb.Close(); err != nil {
		t.Fatalf("не удалось закрыть клиент redis: %v", err)
	}

	got, err := store.GetURL("abc")
	if err == nil {
		t.Fatalf("при закрытом клиенте ожидали ошибку, получили %q, %v", got, err)
	}
	if errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("при закрытом клиенте ожидали ошибку соединения, а не ErrNotFound")
	}
}

func TestNotFound(t *testing.T) {
	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)

	_, err := store.GetURL("missing")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("GetURL: ожидали ErrNotFound, получили %v", err)
	}
	_, err = store.GetLink("missing")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("GetLink: ожидали ErrNotFound, получили %v", err)
	}
}

func TestGetURLIncrementsVisits(t *testing.T) {
	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)
	code := "a"
	url := "https://go.dev"

	if _, err := store.SaveNew(code, url); err != nil {
		t.Fatalf("ошибка при сохранении: %v", err)
	}
	// первый
	if _, err := store.GetURL(code); err != nil {
		t.Fatalf("ошибка при GetURL: %v", err)
	}
	// второй
	if _, err := store.GetURL(code); err != nil {
		t.Fatalf("ошибка при GetURL: %v", err)
	}

	got, err := store.GetLink(code)
	if err != nil {
		t.Fatalf("ошибка при GetLink: %v", err)
	}
	if got.Visits != 2 {
		t.Fatalf("ожидали Visits == 2, получили %d", got.Visits)
	}
}

func TestGetLinkDoesNotChangeVisits(t *testing.T) {
	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)
	code := "a"
	url := "https://go.dev"

	if _, err := store.SaveNew(code, url); err != nil {
		t.Fatalf("ошибка при сохранении: %v", err)
	}

	_, err := store.GetLink(code)
	if err != nil {
		t.Fatalf("ошибка при GetLink: %v", err)
	}

	got, err := store.GetLink(code)
	if err != nil {
		t.Fatalf("ошибка при GetLink: %v", err)
	}
	if got.Visits != 0 {
		t.Fatalf("после GetLink ожидали Visits = 0, получили %d", got.Visits)
	}
}

func TestGetURLRefreshTTL(t *testing.T) {
	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)
	code := "a"
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	if _, err := store.SaveNew(code, "https://go.dev"); err != nil {
		t.Fatalf("ошибка при сохранении: %v", err)
	}

	shortTTL := 10 * time.Second
	if err := store.rdb.Expire(ctx, linkKey(code), shortTTL).Err(); err != nil {
		t.Fatalf("не удалось уменьшить TTL: %v", err)
	}

	if _, err := store.GetURL(code); err != nil {
		t.Fatalf("ошибка при GetURL: %v", err)
	}

	remaining, err := store.rdb.TTL(ctx, linkKey(code)).Result()
	if err != nil {
		t.Fatalf("не удалось получить TTL: %v", err)
	}
	if remaining <= shortTTL {
		t.Fatalf("ожидали, что GetURL продлит TTL больше %v, получили %v", shortTTL, remaining)
	}
	if remaining > ttl {
		t.Fatalf("ожидали TTL не больше %v, получили %v", ttl, remaining)
	}
}

func TestSaveNewConcurrentSameCode(t *testing.T) {
	const n = 10
	var winnerURL string

	var mu sync.Mutex
	var wg sync.WaitGroup

	wins := 0 // победитель в любом случае должен быть 1.

	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)

	for i := range n {
		wg.Go(func() {
			url := fmt.Sprintf("https://go.dev/%d", i)
			created, err := store.SaveNew("same", url)
			if err != nil {
				t.Errorf("ошибка при сохранении: %v", err)
				return
			}
			if created {
				mu.Lock()
				defer mu.Unlock()
				winnerURL = url
				wins++
			}
		})
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("ожидали wins = 1, получили %d", wins)
	}
	got, err := store.GetLink("same")
	if err != nil {
		t.Fatalf("ошибка при получении: %v", err)
	}
	if got.URL != winnerURL {
		t.Fatalf("ожидали URL %q, получили %q", winnerURL, got.URL)
	}

}

func TestGetURLConcurrentVisits(t *testing.T) {
	const n = 50

	var wg sync.WaitGroup

	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)
	code := "abc"
	wantURL := "https://go.dev"
	_, err := store.SaveNew(code, wantURL)
	if err != nil {
		t.Fatalf("не удалось сохранить ссылку, %v", err)
	}
	for range n {
		wg.Go(func() {
			got, err := store.GetURL(code)
			if err != nil {
				t.Errorf("не удалось выполнить GET к коду, %v", err)
				return
			}
			if got != wantURL {
				t.Errorf("ожидали URL %q, получили %q", wantURL, got)
				return
			}
		})
	}
	wg.Wait()

	link, err := store.GetLink(code)
	if err != nil {
		t.Fatalf("не удалось получить данные ссылки: %v", err)
	}
	if link.Visits != n {
		t.Fatalf("ожидали %d visits, получили %d", n, link.Visits)
	}
}

func TestGetLinkDoesNotRefreshTTL(t *testing.T) {
	const n = 50

	ttl := 5 * time.Minute
	store := newTestStore(t, ttl)
	code := "abc"
	wantURL := "https://go.dev"

	if _, err := store.SaveNew(code, wantURL); err != nil {
		t.Fatalf("не удалось сохранить ссылку: %v", err)
	}

	ctx := context.Background()

	shortTTL := 10 * time.Second
	if err := store.rdb.Expire(ctx, linkKey(code), shortTTL).Err(); err != nil {
		t.Fatalf("не удалось уменьшить TTL: %v", err)
	}

	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			got, err := store.GetLink(code)
			if err != nil {
				t.Errorf("не удалось выполнить GetLink: %v", err)
				return
			}
			if got.URL != wantURL {
				t.Errorf("ожидали URL %q, получили %q", wantURL, got.URL)
			}
			if got.Visits != 0 {
				t.Errorf("ожидали 0 визитов, получили %d", got.Visits)
			}
		})
	}

	wg.Wait()

	remTTL, err := store.rdb.TTL(ctx, linkKey(code)).Result()
	if err != nil {
		t.Fatalf("не удалось получить TTL: %v", err)
	}
	if remTTL <= 0 || remTTL > shortTTL {
		t.Fatalf("TTL не должен был обновиться: ожидали <= %v, получили %v", shortTTL, remTTL)
	}
}
