package llm

import (
	"context"
	"time"
)

type Engine struct {
	Parser Parser
	Now    func() time.Time
}

func NewEngine(parser Parser) *Engine {
	return &Engine{Parser: parser, Now: time.Now}
}

func (e *Engine) ParseCapture(ctx context.Context, req ParseRequest) (ParseResult, error) {
	result, err := e.attempt(ctx, req)
	if err == nil {
		return result, nil
	}
	retry := req
	retry.RepairError = err.Error()
	retry.PreviousJSON = result.RawJSON
	return e.attempt(ctx, retry)
}

func (e *Engine) attempt(ctx context.Context, req ParseRequest) (ParseResult, error) {
	result, err := e.Parser.ParseCapture(ctx, req)
	if err != nil {
		return result, err
	}
	result.ModelJSON = result.RawJSON
	if err := e.finish(req.Raw, &result); err != nil {
		return result, err
	}
	if err := Verify(req.Raw, result.Tasks); err != nil {
		return result, err
	}
	return result, nil
}

func (e *Engine) finish(raw string, result *ParseResult) error {
	now := time.Now()
	if e.Now != nil {
		now = e.Now()
	}
	result.Tasks = Normalize(raw, result.Tasks)
	if err := ResolveTasks(result.Tasks, now); err != nil {
		return err
	}
	encoded, err := encodeOutput(result.Tasks)
	if err != nil {
		return err
	}
	result.RawJSON = encoded
	return nil
}
