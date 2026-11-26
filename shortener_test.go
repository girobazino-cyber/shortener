package main

import (
	"errors"
	"strings"
	"testing"
)

type fakeStore struct {
	data       map[string]string
	saveCalled bool
}

func newFakeStore() *fakeStore {
	return &fakeStore{data: map[string]string{}}
}

const timesToLie = 2

func (f *fakeStore) SaveNew(code, url string) bool {
	f.saveCalled = true
	_, ok := f.data[code]
	if ok {
		return false
	}
	f.data[code] = url
	return true

}

func (f *fakeStore) Get(code string) (string, bool) {
	url, ok := f.data[code]

	return url, ok
}

func occupiedShortenValidURL(t *testing.T) {
	for i := 0; i < timesToLie; i++ {

	}
}

func TestShortenValidURL(t *testing.T) {
	fake := newFakeStore()
	url := "https://go.dev"
	baseUrl := "http://test/"
	svc := NewService(fake, baseUrl)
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
	svc := NewService(fake, "http://test/")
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
