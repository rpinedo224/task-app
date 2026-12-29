package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Probe struct {
	Endpoint string
	Model    string
	APIKey   string
	HTTP     *http.Client
	TTL      time.Duration
	Now      func() time.Time

	mu      sync.Mutex
	ready   bool
	checked time.Time
}

type modelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

func NewProbe(endpoint, model string) *Probe {
	return &Probe{
		Endpoint: strings.TrimRight(endpoint, "/"),
		Model:    model,
		HTTP:     &http.Client{Timeout: ProbeTimeout},
		TTL:      ReadyTTL,
		Now:      time.Now,
	}
}

func (p *Probe) Ready(ctx context.Context) bool {
	now := p.now()
	p.mu.Lock()
	if !p.checked.IsZero() && now.Sub(p.checked) < p.ttl() {
		ready := p.ready
		p.mu.Unlock()
		return ready
	}
	p.mu.Unlock()

	ready := p.check(ctx)

	p.mu.Lock()
	p.ready = ready
	if ready {
		p.checked = now
	} else {
		p.checked = time.Time{}
	}
	p.mu.Unlock()
	return ready
}

func (p *Probe) Invalidate() {
	p.mu.Lock()
	p.ready = false
	p.checked = time.Time{}
	p.mu.Unlock()
}

func (p *Probe) CachedReady() (bool, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.checked.IsZero() {
		return false, false
	}
	return p.ready, true
}

func (p *Probe) check(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.Endpoint+"/v1/models", nil)
	if err != nil {
		return false
	}
	if p.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.APIKey)
	}
	resp, err := p.HTTP.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return false
	}
	var decoded modelsResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		return false
	}
	for _, model := range decoded.Data {
		if model.ID == p.Model {
			return true
		}
	}
	return false
}

func (p *Probe) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

func (p *Probe) ttl() time.Duration {
	if p.TTL > 0 {
		return p.TTL
	}
	return ReadyTTL
}
