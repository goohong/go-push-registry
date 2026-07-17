package main

import "sync"

type TokenStore struct {
	mu     sync.Mutex
	tokens map[string]string
}

func NewTokenStore() *TokenStore {
	return &TokenStore{tokens: make(map[string]string)}
}

func (s *TokenStore) Register(token, userID string) (previousOwner string, transferred bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	prev, exists := s.tokens[token]
	s.tokens[token] = userID
	if exists && prev != userID {
		return prev, true
	}
	return "", false
}

func (s *TokenStore) userOf(token string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.tokens[token]
}
