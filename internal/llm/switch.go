package llm

import (
	"context"
	"sync"
)

type SwitchParser struct {
	mu    sync.RWMutex
	inner Parser
}

func NewSwitchParser(inner Parser) *SwitchParser {
	if inner == nil {
		inner = StubParser{}
	}
	return &SwitchParser{inner: inner}
}

func (s *SwitchParser) Set(inner Parser) {
	if inner == nil {
		inner = StubParser{}
	}
	s.mu.Lock()
	s.inner = inner
	s.mu.Unlock()
}

func (s *SwitchParser) ParseCapture(ctx context.Context, req ParseRequest) (ParseResult, error) {
	s.mu.RLock()
	inner := s.inner
	s.mu.RUnlock()
	return inner.ParseCapture(ctx, req)
}
