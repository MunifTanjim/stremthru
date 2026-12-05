package nntp

import "context"

type acquireResult struct {
	idx  int
	conn *PooledConnection
	err  error
}

// AcquireFirst acquires a connection from whichever of pools frees one
// first, waiting on all of them at once. A connection acquired after the
// first one goes back to its pool. A pool that fails is no longer waited on;
// when all fail, the error of the first pool is returned. When ctx ends
// first, its error is returned. When pools is empty, ErrNoPools is returned.
func AcquireFirst(ctx context.Context, pools []*Pool) (*PooledConnection, error) {
	switch len(pools) {
	case 0:
		return nil, ErrNoPools
	case 1:
		return pools[0].Acquire(ctx)
	}

	waitCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan acquireResult, len(pools))
	for i, p := range pools {
		go func() {
			conn, err := p.Acquire(waitCtx)
			results <- acquireResult{i, conn, err}
		}()
	}

	errs := make([]error, len(pools))
	for pending := len(pools); pending > 0; pending-- {
		r := <-results
		if r.err == nil {
			// The connection is used with ctx, which outlives waitCtx.
			r.conn.ctx = ctx
			go releaseAcquired(results, pending-1)
			return r.conn, nil
		}
		if err := ctx.Err(); err != nil {
			go releaseAcquired(results, pending-1)
			return nil, err
		}
		pools[r.idx].Log.Debug("failed to acquire connection", "error", r.err, "provider", pools[r.idx].Id())
		errs[r.idx] = r.err
	}
	return nil, errs[0]
}

// releaseAcquired receives the last n results of AcquireFirst, and releases
// the connections acquired after the first one. A connection that skipped
// the health check was not used, so it goes back with its idle and stale
// times unchanged.
func releaseAcquired(results <-chan acquireResult, n int) {
	for range n {
		r := <-results
		if r.err != nil {
			continue
		}
		if r.conn.Connection.unchecked {
			r.conn.releaseUnused()
		} else {
			r.conn.Release()
		}
	}
}
