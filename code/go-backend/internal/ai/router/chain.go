package router

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Status int

func (s Status) Error() string { return fmt.Sprintf("LLM HTTP %d", s) }

func retryable(err error) bool {
	var status Status
	return errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &status) && (status == 429 || status >= 500))
}

type failure struct {
	count int
	until time.Time
}
type Chain struct {
	mu       sync.Mutex
	failures map[string]failure
}

// Only an internal scope identifier is retained. No URL, prompt or credential is cached.
func (c *Chain) allow(scope string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Now().After(c.failures[scope].until)
}

func (c *Chain) record(scope string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil {
		delete(c.failures, scope)
		return
	}
	if !retryable(err) {
		return
	}
	if c.failures == nil {
		c.failures = make(map[string]failure)
	}
	if len(c.failures) >= 1024 {
		for k, v := range c.failures {
			if time.Now().After(v.until) {
				delete(c.failures, k)
			}
		}
	}
	if len(c.failures) >= 1024 {
		return
	}
	f := c.failures[scope]
	f.count++
	if f.count >= 3 {
		f.until = time.Now().Add(30 * time.Second)
	}
	c.failures[scope] = f
}

type Target struct {
	Scope  string
	Config Config
}

func (c *Chain) Run(ctx context.Context, targets []Target, messages []Message, timeout time.Duration) (string, error) {
	last := errors.New("模型暂时熔断，请稍后重试")
	attempts := 0
	for _, target := range targets {
		if !c.allow(target.Scope) {
			continue
		}
		for i := 0; i < 2 && attempts < 4; i++ {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			if i > 0 {
				select {
				case <-ctx.Done():
					return "", ctx.Err()
				case <-time.After(150 * time.Millisecond):
				}
			}
			attempts++
			text, err := Call(ctx, min(timeout, 5*time.Second), target.Config, messages)
			c.record(target.Scope, err)
			if err == nil {
				return text, nil
			}
			last = err
			if !retryable(err) || !c.allow(target.Scope) {
				break
			}
		}
	}
	return "", last
}
