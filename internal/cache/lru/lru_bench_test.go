package lru

import (
	"strconv"
	"testing"
)

func BenchmarkGetHit(b *testing.B) {
	b.ReportAllocs()
	cache := New(100)
	code := "qwerty"
	cache.Set(code, "https://go.dev")
	for b.Loop() {
		cache.Get(code)
	}
}

func BenchmarkSetEvict(b *testing.B) {
	b.ReportAllocs()

	capacity := 1000
	keyCount := capacity * 2

	keys := make([]string, keyCount)
	for i := range keys {
		keys[i] = "code" + strconv.Itoa(i) // "code0", "code1", ... "code1999"
	}

	cache := New(capacity)

	for _, k := range keys[:capacity] { // заполнили первыми 1000: code0..code999
		cache.Set(k, "https://go.dev")
	}

	i := capacity
	for b.Loop() {
		cache.Set(keys[i%len(keys)], "https://go.dev")
		i++
	}
}

func BenchmarkGetHitParallel(b *testing.B) {
	b.ReportAllocs()
	cache := New(1000)
	code := "qwerty"
	cache.Set(code, "https://go.dev")
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			cache.Get(code)
		}
	})
}
