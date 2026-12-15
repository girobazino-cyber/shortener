package service

import (
	"errors"
	"shortener/internal/domain"
	"strings"
	"testing"
)

type fakeStore struct {
	data             map[string]string
	saveCalled       bool
	getCalls         int
	recordVisitCalls int
}

type fakeCache struct {
	cache map[string]string
}

func newFakeCache() *fakeCache {
	return &fakeCache{cache: map[string]string{}}
}

func (f *fakeCache) Get(code string) (string, bool) {
	url, ok := f.cache[code]
	return url, ok
}

func (f *fakeCache) Set(code, url string) {
	f.cache[code] = url
}

func TestResolveCacheMiss(t *testing.T) {
	store := newFakeStore()
	store.data["abc"] = "https://go.dev"
	cache := newFakeCache()
	svc := NewService(store, "http://test/", cache)

	got, err := svc.Resolve("abc")
	if err != nil {
		t.Fatalf("не ждали ошибку, получили: %v", err)
	}
	if got != "https://go.dev" {
		t.Errorf("got %s, want https://go.dev", got)
	}
	if store.getCalls != 1 {
		t.Errorf("Get хранилища вызван %d раз, ждали 1", store.getCalls)
	}
	if store.recordVisitCalls != 0 {
		t.Errorf("RecordVisit вызван %d раз, ждали 0 ", store.recordVisitCalls)
	}
	if cache.cache["abc"] != "https://go.dev" {
		t.Errorf("url должен лежать в кэше, got %s", cache.cache["abc"])
	}
}

func TestResolveCacheHit(t *testing.T) {
	store := newFakeStore()
	store.data["abc"] = "https://go.dev"
	cache := newFakeCache()
	cache.Set("abc", "https://go.dev")
	svc := NewService(store, "http://test/", cache)

	got, err := svc.Resolve("abc")
	if err != nil {
		t.Fatalf("не ждали ошибку, получили: %v", err)
	}
	if got != "https://go.dev" {
		t.Errorf("got %s, want https://go.dev", got)
	}
	if store.getCalls != 0 {
		t.Errorf("Get хранилища вызван %d раз, ждали 0", store.getCalls)
	}
	if store.recordVisitCalls != 1 {
		t.Errorf("RecordVisit вызван %d раз, ждали 1", store.recordVisitCalls)
	}
}

func TestResolveCacheHitExpiredLink(t *testing.T) {
	store := newFakeStore() // В базе пусто (уже удалена/истекла)
	cache := newFakeCache()
	cache.Set("abc", "https://go.dev") // А в кэше ещё осталась
	svc := NewService(store, "http://test/", cache)

	got, err := svc.Resolve("abc")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("want %v, got %v", domain.ErrNotFound, err)
	}
	if got != "" {
		t.Errorf("want empty url, got %s", got)
	}
}

type noCache struct{}

func (noCache) Get(code string) (string, bool) { return "", false }
func (noCache) Set(code, url string)           {}

type countLies struct {
	data     map[string]string
	lieTimes int
	calls    int
}

func newCountLies(lieTimes int) *countLies {
	return &countLies{data: map[string]string{}, lieTimes: lieTimes}
}

func newFakeStore() *fakeStore {
	return &fakeStore{data: map[string]string{}}
}

func (f *countLies) SaveNew(code, url string) (bool, error) {
	if f.calls < f.lieTimes {
		f.calls++
		return false, nil
	}
	f.calls++
	f.data[code] = url
	return true, nil
}
func (f *countLies) Get(code string) (string, error) {
	url, ok := f.data[code]
	if !ok {
		return "", domain.ErrNotFound
	}
	return url, nil
}

func (f *fakeStore) SaveNew(code, url string) (bool, error) {
	f.saveCalled = true
	_, ok := f.data[code]
	if ok {
		return false, nil
	}
	f.data[code] = url
	return true, nil

}

func (f *fakeStore) Get(code string) (string, error) {
	f.getCalls++
	url, ok := f.data[code]
	if !ok {
		return "", domain.ErrNotFound
	}
	return url, nil
}

func (f *fakeStore) RecordVisit(code string) error {
	f.recordVisitCalls++
	_, ok := f.data[code]
	if !ok {
		return domain.ErrNotFound
	}
	return nil
}
func (f *countLies) RecordVisit(code string) error {
	return nil
}

func (f *fakeStore) GetStat(code string) (domain.Stats, error) {
	return domain.Stats{}, domain.ErrNotFound
}

func (f *countLies) GetStat(code string) (domain.Stats, error) {
	return domain.Stats{}, domain.ErrNotFound
}

func TestShortenRetriesWhenBusy(t *testing.T) {
	busy := newCountLies(2)
	url := "https://go.dev"
	baseURL := "http://test/"
	svc := NewService(busy, baseURL, noCache{})

	short, err := svc.Shorten(url)
	if err != nil {
		t.Fatalf("после двух ЗАНЯТО сервис должен был найти свободный код, получили ошибку: %v", err)
	}

	if busy.calls != 3 {
		t.Errorf("SaveNew вызван %d раз, ждали 3 (2 отказа + 1 успех)", busy.calls)
	}

	if !strings.HasPrefix(short, baseURL) {
		t.Errorf("got %s, want prefix %s", short, baseURL)
	}

	code := strings.TrimPrefix(short, baseURL)
	if got := busy.data[code]; got != url {
		t.Errorf("по коду %s сохранено %s, ждали %s", code, got, url)
	}
}

func TestShortenGivesUpWhenAlwaysBusy(t *testing.T) {
	busy := newCountLies(1000)
	url := "https://go.dev"
	baseURL := "http://test/"
	svc := NewService(busy, baseURL, noCache{})

	short, err := svc.Shorten(url)
	if !errors.Is(err, ErrNoFreeCode) {
		t.Errorf("want %v, got %v", ErrNoFreeCode, err)
	}
	if short != "" {
		t.Errorf("want empty, got %s", short)
	}
	if busy.calls != maxAttempts {
		t.Errorf("want %d, got %d", maxAttempts, busy.calls)
	}

}

func TestShortenValidURL(t *testing.T) {
	fake := newFakeStore()
	url := "https://go.dev"
	baseUrl := "http://test/"
	svc := NewService(fake, baseUrl, noCache{})
	short, err := svc.Shorten(url)
	if err != nil {
		t.Fatalf("для нормальной ссылки ошибки быть не должно,получили. %v ", err)
	}
	if !strings.HasPrefix(short, baseUrl) {
		t.Errorf("got %q, want prefix %q", short, baseUrl)
	}
	code := strings.TrimPrefix(short, baseUrl)
	if got := fake.data[code]; got != url {
		t.Errorf("got %q, want %q", got, url)
	}
}

func TestShortenInvalidUrl(t *testing.T) {
	fake := newFakeStore()
	svc := NewService(fake, "http://test/", noCache{})
	short, err := svc.Shorten("кот")
	if !errors.Is(err, ErrInvalidURL) {
		t.Errorf("want %v, got %v", ErrInvalidURL, err)
	}
	if short != "" {
		t.Errorf("want empty, got %q", short)
	}
	if fake.saveCalled {
		t.Errorf("надеялись что SaveNew не будет вызван для неправильного URL")
	}

}
