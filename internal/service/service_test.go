package service

import (
	"errors"
	"shortener/internal/domain"
	"shortener/internal/storage"
	"testing"
)

var errDB = errors.New("база упала")

type fakeStore struct {
	data             map[string]string
	links            map[string]domain.Link
	saveCalled       bool
	getCalls         int
	recordVisitCalls int
	getURLErr        error
	saveErr          error
	recordVisitErr   error
	getLinkErr       error
}

type fakeCache struct {
	cache map[string]string
}

type countLies struct {
	data     map[string]string
	lieTimes int
	calls    int
}

func newFakeCache() *fakeCache {
	return &fakeCache{cache: map[string]string{}}
}

func newCountLies(lieTimes int) *countLies {
	return &countLies{data: map[string]string{}, lieTimes: lieTimes}
}

func newFakeStore() *fakeStore {
	return &fakeStore{data: map[string]string{}}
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
	svc := NewLinkService(store, cache, nil)

	got, err := svc.Resolve("abc")
	if err != nil {
		t.Fatalf("не ждали ошибку, получили: %v", err)
	}
	if got != "https://go.dev" {
		t.Errorf("got %s, want https://go.dev", got)
	}
	if store.getCalls != 1 {
		t.Errorf("GetURL хранилища вызван %d раз, ждали 1", store.getCalls)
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
	svc := NewLinkService(store, cache, nil)

	got, err := svc.Resolve("abc")
	if err != nil {
		t.Fatalf("не ждали ошибку, получили: %v", err)
	}
	if got != "https://go.dev" {
		t.Errorf("got %s, want https://go.dev", got)
	}
	if store.getCalls != 0 {
		t.Errorf("GetURL хранилища вызван %d раз, ждали 0", store.getCalls)
	}
	if store.recordVisitCalls != 1 {
		t.Errorf("RecordVisit вызван %d раз, ждали 1", store.recordVisitCalls)
	}
}

func TestResolveCacheHitExpiredLink(t *testing.T) {
	store := newFakeStore() // В базе пусто (уже удалена/истекла)
	cache := newFakeCache()
	cache.Set("abc", "https://go.dev") // А в кэше ещё осталась
	svc := NewLinkService(store, cache, nil)

	got, err := svc.Resolve("abc")
	if !errors.Is(err, ErrLinkNotFound) {
		t.Errorf("want %v, got %v", ErrLinkNotFound, err)
	}
	if got != "" {
		t.Errorf("want empty url, got %s", got)
	}
}

type noCache struct{}

func (noCache) Get(code string) (string, bool) { return "", false }
func (noCache) Set(code, url string)           {}

func (f *countLies) SaveNew(code, url string) (bool, error) {
	if f.calls < f.lieTimes {
		f.calls++
		return false, nil
	}
	f.calls++
	f.data[code] = url
	return true, nil
}
func (f *countLies) GetURL(code string) (string, error) {
	url, ok := f.data[code]
	if !ok {
		return "", storage.ErrNotFound
	}
	return url, nil
}

func (f *fakeStore) SaveNew(code, url string) (bool, error) {
	f.saveCalled = true
	if f.saveErr != nil {
		return false, f.saveErr
	}
	_, ok := f.data[code]
	if ok {
		return false, nil
	}
	f.data[code] = url
	return true, nil
}
func TestShortenStorageError(t *testing.T) {
	store := &fakeStore{saveErr: errDB}
	svc := NewLinkService(store, noCache{}, nil)
	_, err := svc.Shorten("https://go.dev")
	if !errors.Is(err, errDB) {
		t.Fatalf("ожидали ошибку %v, получили %v", errDB, err)
	}
}

func (f *fakeStore) GetURL(code string) (string, error) {
	f.getCalls++
	if f.getURLErr != nil {
		return "", f.getURLErr
	}

	url, ok := f.data[code]
	if !ok {
		return "", storage.ErrNotFound
	}
	return url, nil
}
func TestResolveStorageError(t *testing.T) {
	errDB := errors.New("база упала")
	store := &fakeStore{getURLErr: errDB}
	svc := NewLinkService(store, noCache{}, nil)
	_, err := svc.Resolve("awd")
	if !errors.Is(err, errDB) {
		t.Fatalf("ожидали ошибку %v, получили %v", errDB, err)
	}
}

func (f *fakeStore) RecordVisit(code string) error {
	f.recordVisitCalls++
	if f.recordVisitErr != nil {
		return f.recordVisitErr
	}
	_, ok := f.data[code]
	if !ok {
		return storage.ErrNotFound
	}
	return nil
}

func TestResolvePublishVisitErrorReturnsURL(t *testing.T) {
	store := newFakeStore()
	store.recordVisitErr = errDB
	cache := newFakeCache()
	cache.Set("abc", "https://go.dev")

	svc := NewLinkService(store, cache, nil)
	got, err := svc.Resolve("abc")
	if err != nil {
		t.Fatalf("ожидали nil, получили ошибку: %v", err)
	}
	if got != "https://go.dev" {
		t.Fatalf("ожидали URL https://go.dev, получили %q", got)
	}
}

func TestResolveCacheMissNotFound(t *testing.T) {
	store := newFakeStore()
	svc := NewLinkService(store, noCache{}, nil)

	got, err := svc.Resolve("missing")
	if !errors.Is(err, ErrLinkNotFound) {
		t.Fatalf("ожидали ошибку %v, получили %v", ErrLinkNotFound, err)
	}
	if got != "" {
		t.Errorf("ожидали пустой URL, получили %q", got)
	}
}

func (f *countLies) RecordVisit(code string) error {
	return nil
}

func (f *fakeStore) GetLink(code string) (domain.Link, error) {
	if f.getLinkErr != nil {
		return domain.Link{}, f.getLinkErr
	}
	url, ok := f.data[code]
	if !ok {
		return domain.Link{}, storage.ErrNotFound
	}
	return domain.Link{URL: url}, nil
}

func TestGetLinkSuccess(t *testing.T) {
	store := newFakeStore()
	store.data["abc"] = "https://go.dev"
	svc := NewLinkService(store, noCache{}, nil)

	got, err := svc.GetLink("abc")
	if err != nil {
		t.Fatalf("не ждали ошибку, получили: %v", err)
	}
	if got.URL != "https://go.dev" {
		t.Errorf("получили %q, ожидали %q", got.URL, "https://go.dev")
	}
}

func TestGetLinkNotFound(t *testing.T) {
	store := newFakeStore()
	svc := NewLinkService(store, noCache{}, nil)

	_, err := svc.GetLink("missing")
	if !errors.Is(err, ErrLinkNotFound) {
		t.Fatalf("ожидали ошибку %v, получили %v", ErrLinkNotFound, err)
	}
}

func TestGetLinkStorageError(t *testing.T) {
	store := &fakeStore{getLinkErr: errDB}
	svc := NewLinkService(store, noCache{}, nil)

	_, err := svc.GetLink("abc")
	if !errors.Is(err, errDB) {
		t.Fatalf("ожидали ошибку %v, получили %v", errDB, err)
	}
}

func (f *countLies) GetLink(code string) (domain.Link, error) {
	return domain.Link{}, storage.ErrNotFound
}

func TestShortenRetriesWhenBusy(t *testing.T) {
	busy := newCountLies(2)
	url := "https://go.dev"
	svc := NewLinkService(busy, noCache{}, nil)

	code, err := svc.Shorten(url)
	if err != nil {
		t.Fatalf("после двух ЗАНЯТО сервис должен был найти свободный код, получили ошибку: %v", err)
	}

	if busy.calls != 3 {
		t.Errorf("SaveNew вызван %d раз, ждали 3 (2 отказа + 1 успех)", busy.calls)
	}

	if code == "" {
		t.Fatal("ждали непустой код, получили пустую строку")
	}

	if got := busy.data[code]; got != url {
		t.Errorf("по коду %s сохранено %s, ждали %s", code, got, url)
	}
}

func TestShortenGivesUpWhenAlwaysBusy(t *testing.T) {
	busy := newCountLies(1000)
	url := "https://go.dev"

	svc := NewLinkService(busy, noCache{}, nil)
	code, err := svc.Shorten(url)
	if !errors.Is(err, ErrNoFreeCode) {
		t.Errorf("want %v, got %v", ErrNoFreeCode, err)
	}
	if code != "" {
		t.Errorf("want empty, got %s", code)
	}
	if busy.calls != maxAttempts {
		t.Errorf("want %d, got %d", maxAttempts, busy.calls)
	}

}

func TestShortenValidURL(t *testing.T) {
	fake := newFakeStore()
	url := "https://go.dev"

	svc := NewLinkService(fake, noCache{}, nil)
	code, err := svc.Shorten(url)

	if err != nil {
		t.Fatalf("для нормальной ссылки ошибки быть не должно,получили. %v ", err)
	}
	if code == "" {
		t.Fatal("ждали непустой код, получили пустую строку")
	}
	if got := fake.data[code]; got != url {
		t.Errorf("got %q, want %q", got, url)
	}
}

func TestShortenInvalidUrl(t *testing.T) {
	fake := newFakeStore()

	svc := NewLinkService(fake, noCache{}, nil)
	code, err := svc.Shorten("кот")

	if !errors.Is(err, ErrInvalidURL) {
		t.Errorf("want %v, got %v", ErrInvalidURL, err)
	}
	if code != "" {
		t.Errorf("want empty, got %q", code)
	}
	if fake.saveCalled {
		t.Errorf("надеялись что SaveNew не будет вызван для неправильного URL")
	}
}
