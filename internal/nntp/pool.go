package nntp

import (
	"context"
	"errors"
	"math"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/jackc/puddle/v2"
)

type PoolConfig struct {
	ConnectionConfig

	Log *logger.Logger

	MinSize int32
	MaxSize int32

	HealthCheckTimeout time.Duration
	ReconnectTimeout   time.Duration
	ReconnectDelay     time.Duration
}

func (c *PoolConfig) Id() string {
	return c.Host + ":" + strconv.Itoa(c.Port) + ":" + c.Username
}

func (c *PoolConfig) setDefaults() {
	if c.Log == nil {
		c.Log = logger.Scoped("nntp/pool")
	}
	if c.MinSize < 0 {
		c.MinSize = 0
	}
	if c.MaxSize <= 0 {
		c.MaxSize = 10
	}
	if c.MinSize > c.MaxSize {
		c.MinSize = c.MaxSize
	}
	if c.HealthCheckTimeout <= 0 {
		c.HealthCheckTimeout = 10 * time.Second
	}
	if c.ReconnectTimeout <= 0 {
		c.ReconnectTimeout = 30 * time.Second
	}
	if c.ReconnectDelay <= 0 {
		c.ReconnectDelay = 1 * time.Minute
	}
	// Set here, before connections are made concurrently, so that Connect
	// only reads them.
	c.ConnectionConfig.setDefaults()
}

type PoolState string

const (
	PoolStateAuthFailed PoolState = "auth_failed"
	PoolStateConnecting PoolState = "connecting"
	PoolStateOffline    PoolState = "offline"
	PoolStateOnline     PoolState = "online"
	PoolStateDisabled   PoolState = "disabled"
)

type Pool struct {
	Log *logger.Logger

	id     string
	pool   *puddle.Pool[*Connection]
	config *PoolConfig

	closeCh chan struct{}
	closed  atomic.Bool

	state      PoolState
	stateMutex sync.RWMutex
	wg         sync.WaitGroup

	reconnectScheduled atomic.Bool
}

func (p *Pool) Id() string {
	if p.id == "" {
		p.id = p.config.Id()
	}
	return p.id
}

func (p *Pool) GetState() PoolState {
	p.stateMutex.RLock()
	defer p.stateMutex.RUnlock()
	return p.state
}

func (p *Pool) SetState(state PoolState) {
	p.stateMutex.Lock()
	defer p.stateMutex.Unlock()
	p.state = state
}

func (p *Pool) MaxSize() int32 {
	return p.config.MaxSize
}

func (p *Pool) MinSize() int32 {
	return p.config.MinSize
}

func NewPool(config *PoolConfig) (*Pool, error) {
	if config.Host == "" {
		panic("nntp: missing host")
	}

	config.setDefaults()

	p := &Pool{
		Log:     config.Log,
		id:      config.Id(), // set before use, as Id is called concurrently
		config:  config,
		state:   PoolStateOnline,
		closeCh: make(chan struct{}),
	}

	constructor := func(ctx context.Context) (*Connection, error) {
		conn := &Connection{}
		if err := conn.Connect(ctx, &config.ConnectionConfig); err != nil {
			return nil, err
		}
		return conn, nil
	}

	destructor := func(conn *Connection) {
		conn.Close()
	}

	poolConfig := &puddle.Config[*Connection]{
		Constructor: constructor,
		Destructor:  destructor,
		MaxSize:     config.MaxSize,
	}

	pool, err := puddle.NewPool(poolConfig)
	if err != nil {
		return nil, err
	}

	p.pool = pool

	if config.MinSize > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := p.ensureMinSize(ctx); err != nil {
			p.Log.Warn("failed to ensure min size at startup", "error", err)
		}
	}

	return p, nil
}

func (p *Pool) ensureMinSize(ctx context.Context) error {
	totalCount := p.pool.Stat().TotalResources()
	for range p.config.MinSize - totalCount {
		c, err := p.Acquire(ctx)
		if err != nil {
			return err
		}
		c.Release()
	}
	return nil
}

func (p *Pool) handleConnectionFailure(errs ...error) {
	p.Log.Error("connection failure", "err", errors.Join(errs...), "id", p.Id())

	for _, err := range errs {
		var nntpErr *Error
		if errors.As(err, &nntpErr) {
			if nntpErr.isAuthError() {
				p.Log.Warn("connection failure - marking auth failed", "error", nntpErr, "id", p.Id())
				p.SetState(PoolStateAuthFailed)
				return
			}
		}
	}

	currentState := p.GetState()

	if currentState == PoolStateOnline || currentState == PoolStateConnecting {
		p.Log.Warn("connection failure - marking offline", "prev_state", currentState, "id", p.Id())
		p.SetState(PoolStateOffline)
		if currentState == PoolStateOnline {
			p.destroyAllIdles()
		}
		p.scheduleReconnect()
	}
}

func (p *Pool) IsOnline() bool {
	state := p.GetState()
	return state == PoolStateOnline
}

func (p *Pool) doReconnect(ctx context.Context) bool {
	switch p.GetState() {
	case PoolStateDisabled, PoolStateAuthFailed:
		return false
	}

	p.SetState(PoolStateConnecting)

	reconnectCtx, cancelReconnectCtx := context.WithTimeout(ctx, p.config.ReconnectTimeout)
	defer cancelReconnectCtx()

	c, err := p.pool.Acquire(reconnectCtx)
	if err != nil {
		p.Log.Error("reconnection attempt failed", "error", err, "id", p.Id())
		p.SetState(PoolStateOffline)
		return false
	}

	defer c.Release()

	p.SetState(PoolStateOnline)
	return true
}

func (p *Pool) scheduleReconnect() {
	if !p.reconnectScheduled.CompareAndSwap(false, true) {
		return
	}

	maxInterval := time.Duration(math.Pow(2, 4)) * p.config.ReconnectDelay

	p.wg.Go(func() {
		defer p.reconnectScheduled.Store(false)

		p.Log.Debug("starting reconnection loop", "id", p.Id())

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		interval := p.config.ReconnectDelay
		attempt := 0

		for {
			select {
			case <-p.closeCh:
				p.Log.Debug("reconnection loop stopped", "id", p.Id(), "reason", "stop signal")
				return
			case <-time.After(interval):
				if p.closed.Load() {
					p.Log.Debug("reconnection loop stopped", "id", p.Id(), "reason", "pool closed")
					return
				}

				state := p.GetState()
				if state != PoolStateOffline {
					p.Log.Debug("reconnection loop stopped", "id", p.Id(), "reason", "state changed", "state", state)
					return
				}

				attempt++
				p.Log.Debug("attempting reconnection", "id", p.Id(), "attempt", attempt, "backoff", interval)

				if p.doReconnect(ctx) {
					p.Log.Debug("reconnection successful", "id", p.Id())
					return
				}

				interval = min(interval*2, maxInterval)
				p.Log.Debug("reconnection failed, backing off", "id", p.Id(), "backoff", interval)
			}
		}
	})
}

func (p *Pool) destroyAllIdles() {
	for _, conn := range p.pool.AcquireAllIdle() {
		conn.Destroy()
	}
}

func (p *Pool) PurgeStaleIdles() {
	for _, res := range p.pool.AcquireAllIdle() {
		if res.Value().isStale() {
			p.Log.Trace("purging stale idle connection", "provider", p.Id())
			res.Destroy()
		} else {
			// Keep the idle time, which decides whether Acquire checks
			// the connection.
			res.ReleaseUnused()
		}
	}
}

// maxIdleWithoutHealthCheck is how long a connection whose last response was
// read in full may sit idle and still be handed out without a health check.
const maxIdleWithoutHealthCheck = 30 * time.Second

func (p *Pool) Acquire(ctx context.Context) (*PooledConnection, error) {
	return p.acquire(ctx, false)
}

// acquire returns a connection. A connection released after a response read
// in full, less than maxIdleWithoutHealthCheck ago, skips the health check
// unless forceHealthCheck. The first command on such a connection runs again
// on another one when the server dropped it meanwhile.
func (p *Pool) acquire(ctx context.Context, forceHealthCheck bool) (*PooledConnection, error) {
	maxRetries := 3 + int(p.pool.Stat().IdleResources())

	errs := []error{}
	for attempt := range maxRetries {
		currState := p.GetState()
		if currState != PoolStateOnline && currState != PoolStateConnecting {
			return nil, ErrPoolNotOnline
		}

		p.Log.Trace("Acquire - connection acquiring", "state", currState, "attempt", attempt+1)

		var conn *PooledConnection

		res, err := p.pool.Acquire(ctx)
		if err == nil {
			conn = &PooledConnection{
				Connection: res.Value(),
				resource:   res,
				pool:       p,
				ctx:        ctx,
			}

			if conn.isStale() {
				p.Log.Trace("Acquire - connection stale, destroying", "provider", p.Id())
				conn.Destroy()
				continue
			}

			if !forceHealthCheck && conn.reusable.Load() && res.IdleDuration() < maxIdleWithoutHealthCheck {
				p.Log.Trace("Acquire - health check skipped", "provider", p.Id())
				conn.unchecked = true
			} else {
				// Health check using DATE command - simple, read-only, and widely supported.
				// Note: DATE is optional per RFC 3977 but supported by most usenet servers.
				p.Log.Trace("Acquire - health check", "provider", p.Id())
				_, err = conn.Date()
			}
		}

		if err == nil {
			p.Log.Trace("Acquire - connection acquired", "provider", p.Id())
			return conn, nil
		} else {
			// The caller's context ended: no failure of the provider, even
			// when the error looks like one (DeadlineExceeded is a net.Error).
			if ctxErr := ctx.Err(); ctxErr != nil {
				if conn != nil {
					conn.Destroy()
				}
				return nil, ctxErr
			}
			if isConnectionError(err) {
				p.Log.Trace("Acquire - connection error, retrying", "error", err, "attempt", attempt+1)
				if conn != nil {
					conn.Destroy()
				}
				errs = append(errs, err)
				continue
			}
			if errors.Is(err, context.Canceled) {
				return nil, err
			}
			p.handleConnectionFailure(err)
			return nil, err
		}
	}

	p.handleConnectionFailure(errs...)
	return nil, NewConnectionError("failed to acquire healthy connection after max retries")
}

func (p *Pool) AcquireForGroup(ctx context.Context, group string) (*PooledConnection, error) {
	pc, err := p.Acquire(ctx)
	if err != nil {
		return nil, err
	}

	if pc.currentGroup == group {
		return pc, nil
	}

	_, err = pc.Group(group)
	if err != nil {
		pc.Destroy()
		return nil, err
	}

	return pc, nil
}

func (p *Pool) Stat() *puddle.Stat {
	return p.pool.Stat()
}

func (p *Pool) Close() {
	if p.closed.Swap(true) {
		return
	}

	close(p.closeCh)

	p.wg.Wait()
	p.pool.Close()
}

type PooledConnection struct {
	*Connection
	resource *puddle.Resource[*Connection]
	pool     *Pool
	released atomic.Bool

	// ctx is the context the connection was acquired with, to acquire a
	// replacement with.
	ctx context.Context
	// unchecked is set while the connection has skipped the health check
	// and no command has run on it yet.
	unchecked bool
}

func (pc *PooledConnection) Release() {
	if pc.released.Swap(true) {
		return
	}
	if pc.reusable.Load() {
		pc.staleAt = time.Now().Add(pc.keepAliveTime)
	}
	pc.resource.Release()
}

func (pc *PooledConnection) Destroy() {
	if pc.released.Swap(true) {
		return
	}
	pc.resource.Destroy()
}

func (pc *PooledConnection) Hijack() *Connection {
	if pc.released.Swap(true) {
		return nil
	}
	pc.resource.Hijack()
	return pc.Connection
}

// Body is Connection.Body. On a connection that skipped the health check and
// that the server dropped, it runs on a replacement from the same pool.
func (pc *PooledConnection) Body(spec string) (*Article, error) {
	for {
		article, err := pc.Connection.Body(spec)
		if !pc.replaceIfDropped(err) {
			return article, err
		}
	}
}

// Group is Connection.Group. On a connection that skipped the health check
// and that the server dropped, it runs on a replacement from the same pool.
func (pc *PooledConnection) Group(name string) (*SelectedNewsGroup, error) {
	for {
		group, err := pc.Connection.Group(name)
		if !pc.replaceIfDropped(err) {
			return group, err
		}
	}
}

// Capabilities is Connection.Capabilities. On a connection that skipped the
// health check and that the server dropped, it runs on a replacement from
// the same pool.
func (pc *PooledConnection) Capabilities() (*Capabilities, error) {
	for {
		caps, err := pc.Connection.Capabilities()
		if !pc.replaceIfDropped(err) {
			return caps, err
		}
	}
}

// replaceIfDropped is called after each command, and reports whether the
// command is to run again. Only the first command on a connection that
// skipped the health check runs again, when it failed in transport: the
// connection is destroyed and replaced by a health-checked one from the same
// pool, in the group it had selected. When no replacement can be had, the
// command's error stands and pc is spent.
func (pc *PooledConnection) replaceIfDropped(err error) bool {
	if !pc.unchecked {
		return false
	}
	pc.unchecked = false
	if err == nil || !isTransportError(err) {
		return false
	}

	pc.pool.Log.Trace("connection dropped while idle, replacing", "error", err, "provider", pc.pool.Id())

	group := pc.currentGroup
	pc.Destroy()

	next, acquireErr := pc.pool.acquire(pc.ctx, true)
	if acquireErr != nil {
		return false
	}
	if group != "" && next.currentGroup != group {
		if _, groupErr := next.Connection.Group(group); groupErr != nil {
			next.Destroy()
			return false
		}
	}

	pc.Connection = next.Connection
	pc.resource = next.resource
	pc.released.Store(false)
	return true
}

func (pc *PooledConnection) CurrentGroup() string {
	return pc.currentGroup
}

func (pc *PooledConnection) ProviderId() string {
	return pc.pool.Id()
}
