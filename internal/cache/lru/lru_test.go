package lru

import "testing"

func TestGetMiss(t *testing.T) {
	l := New(2)

	_, ok := l.Get("a")
	if ok {
		t.Fatal("ожидали промах,получили true")
	}
}

func TestSetAndGet(t *testing.T) {
	l := New(2)

	l.Set("a", "https://a.com")
	url, ok := l.Get("a")
	if !ok || url != "https://a.com" {
		t.Fatalf("ожидали https://a.com, url: %q, ok : %v", url, ok)
	}
}

func TestEviction(t *testing.T) {
	l := New(2)

	l.Set("a", "https://a.com")
	l.Set("b", "https://b.com")
	l.Set("c", "https://c.com")

	if _, ok := l.Get("a"); ok {
		t.Fatal("ожидали, что ключ 'a' вытеснится при переполнении")
	}

	if url, ok := l.Get("b"); !ok || url != "https://b.com" {
		t.Fatalf("ожидали https://b.com для ключа 'b', получили url: %q, ok: %v", url, ok)
	}
	if url, ok := l.Get("c"); !ok || url != "https://c.com" {
		t.Fatalf("ожидали https://c.com для ключа 'c', получили url: %q, ok: %v", url, ok)
	}
}
