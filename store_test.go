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

func TestRegisterOwnership(t *testing.T) {
	type reg struct{ token, userID string }

	tests := []struct {
		name            string
		regs            []reg
		wantPrev        string
		wantTransferred bool
		wantOwner       string
	}{
		{
			name:            "신규 등록은 이전이 아니다",
			regs:            []reg{{"token-1", "userA"}},
			wantPrev:        "",
			wantTransferred: false,
			wantOwner:       "userA",
		},
		{
			name:            "다른 유저가 재등록하면 소유권이 이전된다",
			regs:            []reg{{"token-1", "userA"}, {"token-1", "userB"}},
			wantPrev:        "userA",
			wantTransferred: true,
			wantOwner:       "userB",
		},
		{
			name:            "같은 유저의 재등록은 이전이 아니다",
			regs:            []reg{{"token-1", "userA"}, {"token-1", "userA"}},
			wantPrev:        "",
			wantTransferred: false,
			wantOwner:       "userA",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewTokenStore()

			var prev string
			var transferred bool
			for _, r := range tt.regs {
				prev, transferred = store.Register(r.token, r.userID)
			}

			if prev != tt.wantPrev || transferred != tt.wantTransferred {
				t.Errorf("이전 보고: got (%q, %v), want (%q, %v)",
					prev, transferred, tt.wantPrev, tt.wantTransferred)
			}
			if got := store.userOf("token-1"); got != tt.wantOwner {
				t.Errorf("소유자: got %q, want %q", got, tt.wantOwner)
			}
		})
	}
}
