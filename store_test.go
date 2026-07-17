package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestConcurrentRegister(t *testing.T) {
	store := NewTokenStore()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			store.Register("same-token", fmt.Sprintf("user-%d", n))
		}(i)
	}
	wg.Wait()
	store.userOf("same-token")
}

func TestReRegisterTransfersOwnership(t *testing.T) {
	store := NewTokenStore()
	store.Register("token-1", "userA")
	prev, transferred := store.Register("token-1", "userB")

	if !transferred || prev != "userA" {
		t.Errorf("이전 보고가 틀림: prev=%s, transferred=%v", prev, transferred)
	}
	if got := store.userOf("token-1"); got != "userB" {
		t.Errorf("소유자가 이전되지 않음: got %s, want userB", got)
	}
}
