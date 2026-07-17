package main

type TokenStore struct {
	tokens map[string]string
}

func NewTokenStore() *TokenStore {
	return &TokenStore{tokens: make(map[string]string)}
}

func (s *TokenStore) Register(token, userID string) {
	if _, exists := s.tokens[token]; exists {
		return
	}
	s.tokens[token] = userID
}

func (s *TokenStore) userOf(token string) string {
	return s.tokens[token]
}
