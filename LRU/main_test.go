package main

import (
	"sync"
	"testing"
)

func TestLRUBasic(t *testing.T) {
	cache := NewLRU[string, int](2)
	cache.Put("user1", 100)
	cache.Put("user2", 200)

	if val, ok := cache.Get("user1"); !ok || val != 100 {
		t.Errorf("Expected user1=100, got %v", val)
	}

	cache.Put("user1", 150)
	if val, ok := cache.Get("user1"); !ok || val != 150 {
		t.Errorf("Expected updated user1=150, got %v", val)
	}
}

func TestLRUEviction(t *testing.T) {
	cache := NewLRU[string, int](2)
	cache.Put("a", 1)
	cache.Put("b", 2)
	
	cache.Get("a")    
	cache.Put("c", 3)

	if _, ok := cache.Get("b"); ok {
		t.Errorf("Expected 'b' to be evicted, but it was found")
	}

	if cache.Len() != 2 {
		t.Errorf("Expected cache length 2, got %d", cache.Len())
	}
}

func TestLRUConcurrency(t *testing.T) {
	cache := NewLRU[int, int](50)
	var wg sync.WaitGroup
	
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			cache.Put(n%100, n) 
			cache.Get(n % 100)
		}(i)
	}
	
	wg.Wait()
}