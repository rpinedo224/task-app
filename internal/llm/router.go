package llm

import (
	"context"
	"fmt"
	"time"

	"task-app/internal/config"
)

const (
	WarmupTimeout = 90 * time.Second
	readyPoll     = 250 * time.Millisecond
)

type Router struct {
	Client        *Client
	Probe         *Probe
	WarmupTimeout time.Duration
}

func ParserFromConfig(cfg config.LLM) Parser {
	if !cfg.Enabled {
		return StubParser{}
	}
	return &Router{
		Client:        NewClient(cfg.Endpoint, cfg.Model),
		Probe:         NewProbe(cfg.Endpoint, cfg.Model),
		WarmupTimeout: WarmupTimeout,
	}
}

func (r *Router) ParseCapture(ctx context.Context, req ParseRequest) (ParseResult, error) {
	if r.Probe == nil || !r.waitReady(ctx) {
		return ParseResult{}, fmt.Errorf("llama-server unavailable")
	}
	result, err := r.Client.ParseCapture(ctx, req)
	if err != nil && IsUnavailable(err) {
		r.Probe.Invalidate()
	}
	return result, err
}

func (r *Router) waitReady(ctx context.Context) bool {
	if r.Probe.Ready(ctx) {
		return true
	}
	timeout := r.WarmupTimeout
	if timeout <= 0 {
		timeout = WarmupTimeout
	}
	deadline := time.Now().Add(timeout)
	for {
		if time.Now().After(deadline) {
			return r.Probe.Ready(ctx)
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(readyPoll):
		}
		if r.Probe.Ready(ctx) {
			return true
		}
	}
}
