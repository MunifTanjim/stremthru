package stremio_addon

import (
	"context"
	"sync"
)

// sharedCallGroup deduplicates concurrent calls with the same key, like
// singleflight, but ties the call's lifetime to its callers: the context passed
// to fn is cancelled once every caller waiting for the result has left.
type sharedCallGroup[T any] struct {
	mu    sync.Mutex
	calls map[string]*sharedCall[T]
}

type sharedCall[T any] struct {
	done    chan struct{}
	cancel  context.CancelFunc
	waiters int
	val     T
	err     error
}

// Do returns the result of fn for key, starting fn unless a call for key is
// already in flight. A caller whose ctx ends before the result is ready
// returns ctx.Err(); the remaining callers still get the result.
func (g *sharedCallGroup[T]) Do(ctx context.Context, key string, fn func(ctx context.Context) (T, error)) (T, error) {
	g.mu.Lock()
	c, ok := g.calls[key]
	if !ok {
		if g.calls == nil {
			g.calls = map[string]*sharedCall[T]{}
		}
		callCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		c = &sharedCall[T]{done: make(chan struct{}), cancel: cancel}
		g.calls[key] = c
		go g.run(callCtx, key, c, fn)
	}
	c.waiters++
	g.mu.Unlock()

	select {
	case <-c.done:
		return c.val, c.err
	case <-ctx.Done():
	}

	g.mu.Lock()
	select {
	case <-c.done:
		g.mu.Unlock()
		return c.val, c.err
	default:
	}
	c.waiters--
	if c.waiters == 0 {
		c.cancel()
		if g.calls[key] == c {
			delete(g.calls, key)
		}
	}
	g.mu.Unlock()

	var zero T
	return zero, ctx.Err()
}

func (g *sharedCallGroup[T]) run(ctx context.Context, key string, c *sharedCall[T], fn func(ctx context.Context) (T, error)) {
	c.val, c.err = fn(ctx)
	c.cancel()

	g.mu.Lock()
	if g.calls[key] == c {
		delete(g.calls, key)
	}
	close(c.done)
	g.mu.Unlock()
}
