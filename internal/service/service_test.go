package service

import (
	"errors"
	"shortener/internal/domain"
	"shortener/internal/storage"
	"testing"
)

type fakeStore struct {
	data       map[string]string
	saveCalled bool
}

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
func (f *countLies) GetURL(code string) (string, error) {
	url, ok := f.data[code]
	if !ok {
		return "", storage.ErrNotFound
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

func (f *fakeStore) GetURL(code string) (string, error) {
	url, ok := f.data[code]
	if !ok {
		return "", storage.ErrNotFound
	}
	return url, nil
}

func (f *fakeStore) GetLink(code string) (domain.Link, error) {
	return domain.Link{}, storage.ErrNotFound
}

func (f *countLies) GetLink(code string) (domain.Link, error) {
	return domain.Link{}, storage.ErrNotFound
}

func TestShortenRetriesWhenBusy(t *testing.T) {
	busy := newCountLies(2)
	url := "https://go.dev"
	svc := NewLinkService(busy)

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
	svc := NewLinkService(busy)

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

	svc := NewLinkService(fake)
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
	svc := NewLinkService(fake)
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
