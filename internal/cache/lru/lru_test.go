package lru

import (
	"fmt"
	"sync"
	"testing"
)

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

func TestRefresh(t *testing.T) {
	l := New(2)
	l.Set("a", "https://a.com")
	l.Set("b", "https://b.com")

	_, ok := l.Get("a")
	if !ok {
		t.Fatal("ожидалось true при Get существующего кода, получили false")
	}
	l.Set("c", "https://c.com")

	if _, ok := l.Get("b"); ok {
		t.Fatal("ожидалось, что ключ 'b' вытеснится при повторном Get 'a'")
	}
	if url, ok := l.Get("a"); !ok || url != "https://a.com" {
		t.Fatalf("ожидали https://a.com для ключа 'a', получили url: %q, ok: %v", url, ok)
	}
	if url, ok := l.Get("c"); !ok || url != "https://c.com" {
		t.Fatalf("ожидали https://c.com для ключа 'c', получили url: %q, ok: %v", url, ok)
	}
}

func TestSetUpdate(t *testing.T) {
	l := New(2)

	l.Set("a", "x")
	l.Set("a", "y")

	url, ok := l.Get("a")
	if !ok || url != "y" {
		t.Fatalf("ожидали %q, получили url: %q, ok: %v", "y", url, ok)
	}

	if l.ll.Len() != 1 {
		t.Fatalf("ожидали длину списка 1, получили %d", l.ll.Len())
	}
}

func TestNewPanicsOnZeroCapacity(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("ожидали панику при нулевом capacity")
		}
	}()
	New(0)
}

func TestConcurrentAccess(t *testing.T) {
	capacity := 10
	goroutines := 25
	c := New(capacity)

	var wg sync.WaitGroup
	for i := range goroutines {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			code := fmt.Sprintf("key - %d", id)
			url := fmt.Sprintf("https://%d.com", id)
			c.Set(code, url)
			c.Get(code)
			c.Set("shared", url)
			c.Get("shared")
			// Если проверять что в мапе есть shared, это может быть не всегда правдой,
			// потому что другие ключи могут вытеснить его.
			// Поэтому тест на проверку не пишем.
		}(i)
	}
	wg.Wait()
	if c.ll.Len() > capacity {
		t.Fatalf("Длина списка %d превышает %d", c.ll.Len(), capacity)
	}
	if c.ll.Len() != len(c.items) {
		t.Fatalf("Длина списка %d не совпадает с размером мапы %d ", c.ll.Len(), len(c.items))
	}
}
