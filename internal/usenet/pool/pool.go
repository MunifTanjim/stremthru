package usenet_pool

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/MunifTanjim/stremthru/internal/nntp"
	"github.com/MunifTanjim/stremthru/internal/usenet/nzb"
	usenet_stats "github.com/MunifTanjim/stremthru/internal/usenet/stats"
	"github.com/MunifTanjim/stremthru/internal/util"
)

var ErrNoProvidersConfigured = errors.New("usenet: no providers configured")
var ErrNoProvidersAvailable = errors.New("usenet: no available providers")
var ErrArticleNotFound = errors.New("usenet: article not found")

type contextKey string

const NZBHashContextKey contextKey = "nzb_hash"

// maxConnectionFailuresPerProvider limits retries per provider before excluding it
const maxConnectionFailuresPerProvider = 2

// sharedSegmentFetchTimeout bounds a segment fetch, which runs detached from the request that started it
const sharedSegmentFetchTimeout = 2 * time.Minute

type ProviderConfig struct {
	nntp.PoolConfig
	Priority int
	IsBackup bool
}

type Config struct {
	Log                  *logger.Logger
	Providers            []ProviderConfig
	RequiredCapabilities []string
	MinConnections       int
	SegmentCache         SegmentCache
}

func (conf *Config) setDefaults() {
	if conf.Log == nil {
		conf.Log = logger.Scoped("usenet/pool")
	}
	slices.SortStableFunc(conf.Providers, func(a, b ProviderConfig) int {
		return a.Priority - b.Priority
	})
	if conf.SegmentCache == nil {
		conf.SegmentCache = getNoopSegmentCache()
	}
}

type providerPool struct {
	*nntp.Pool
	priority int
	isBackup bool
}

// segmentFetch is one in-flight segment fetch shared by all concurrent requesters of that segment.
// singleflight.DoChan is not enough here: it cannot cancel the fetch when the last requester
// leaves, and it re-panics on a goroutine where the panic cannot be recovered.
type segmentFetch struct {
	done    chan struct{}
	cancel  context.CancelFunc
	waiters int // guarded by Pool.fetchesMutex
	data    *SegmentData
	err     error
}

type Pool struct {
	Log                  *logger.Logger
	providers            []*providerPool
	providersMutex       sync.RWMutex
	requiredCapabilities []string
	minConnections       int
	fetches              map[string]*segmentFetch
	fetchesMutex         sync.Mutex
	segmentCache         SegmentCache
}

func NewPool(conf *Config) (*Pool, error) {
	conf.setDefaults()

	up := &Pool{
		Log:                  conf.Log,
		providers:            []*providerPool{},
		requiredCapabilities: conf.RequiredCapabilities,
		minConnections:       conf.MinConnections,
		segmentCache:         conf.SegmentCache,
	}

	for i := range conf.Providers {
		provider := &conf.Providers[i]
		err := up.addProvider(provider)
		if err != nil {
			return nil, err
		}
	}

	up.verifyProviders()

	if err := up.ensureMinSize(context.Background()); err != nil {
		up.Log.Warn("failed to ensure min size at startup", "error", err)
	}

	return up, nil
}

func (p *Pool) ensureMinSize(ctx context.Context) error {
	if p.minConnections == 0 {
		return nil
	}

	currentCount := 0
	for _, provider := range p.providers {
		if provider.IsOnline() {
			currentCount += int(provider.Stat().TotalResources())
		}
	}

	if currentCount >= p.minConnections {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	for range p.minConnections - currentCount {
		c, err := p.GetConnection(ctx, nil, 9, false)
		if err != nil {
			return err
		}
		c.Release()
	}
	return nil
}

func (p *Pool) verifyProvider(provider *providerPool) {
	c, err := provider.Acquire(context.Background())
	if err != nil {
		p.Log.Error("marking provider pool offline due to failed connection test", "error", err, "id", provider.Id())
		provider.SetState(nntp.PoolStateOffline)
		return
	}
	defer c.Release()

	if len(p.requiredCapabilities) > 0 {
		caps, err := c.Capabilities()
		if err != nil {
			p.Log.Error("marking provider pool offline due to failed capabilities test", "error", err, "id", provider.Id())
			provider.SetState(nntp.PoolStateOffline)
			return
		}

		for _, capability := range p.requiredCapabilities {
			if !slices.Contains(caps.Capabilities, capability) {
				p.Log.Warn("marking provider pool disabled due to missing required capability", "capability", capability, "id", provider.Id())
				provider.SetState(nntp.PoolStateDisabled)
				return
			}
		}
	}
}

func (p *Pool) verifyProviders() {
	var wg sync.WaitGroup
	for _, provider := range p.providers {
		wg.Go(func() {
			p.verifyProvider(provider)
		})
	}
	wg.Wait()
}

type ProviderExcluder interface {
	IsExcluded(providerId string) bool
}

func (p *Pool) GetConnection(ctx context.Context, excluder ProviderExcluder, maxPriority int, useBackup bool) (*nntp.PooledConnection, error) {
	p.providersMutex.RLock()
	if len(p.providers) == 0 {
		p.providersMutex.RUnlock()
		return nil, ErrNoProvidersConfigured
	}
	providers := make([]*providerPool, 0, len(p.providers))
	for _, provider := range p.providers {
		if !provider.IsOnline() {
			continue
		}
		if provider.priority > maxPriority {
			continue
		}
		if provider.isBackup != useBackup {
			continue
		}
		if excluder != nil && excluder.IsExcluded(provider.Id()) {
			continue
		}
		providers = append(providers, provider)
	}
	p.providersMutex.RUnlock()

	if len(providers) == 0 {
		return nil, ErrNoProvidersAvailable
	}

	if config.Newz.Flag.ServerPickerRandomize {
		rand.Shuffle(len(providers), func(i, j int) {
			providers[i], providers[j] = providers[j], providers[i]
		})
	}

	for _, provider := range providers {
		if provider.Stat().AcquiredResources() == provider.MaxSize() {
			continue
		}
		conn, err := provider.Acquire(ctx)
		if err == nil {
			return conn, nil
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			p.Log.Trace("failed to acquire connection from provider", "error", err, "provider_id", provider.Id())
		} else {
			p.Log.Debug("failed to acquire connection from provider", "error", err, "provider_id", provider.Id())
		}
	}

	// All are full: take the connection that any of them frees first.
	pools := make([]*nntp.Pool, len(providers))
	for i, provider := range providers {
		pools[i] = provider.Pool
	}
	return nntp.AcquireFirst(ctx, pools)
}

func isArticleNotFoundError(err error) bool {
	var nntpErr *nntp.Error
	if errors.As(err, &nntpErr) {
		return nntpErr.Code == nntp.ErrorCodeNoSuchArticle
	}
	return false
}

func (p *Pool) ensureConnectionGroup(conn *nntp.PooledConnection, groups ...string) error {
	if len(groups) == 0 {
		return nil
	}
	errs := []error{}
	currGroup := conn.CurrentGroup()
	for _, group := range groups {
		if group == currGroup {
			return nil
		}
		_, err := conn.Group(group)
		if err == nil {
			p.Log.Trace("switched connection current group", "group", group)
			return nil
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func (p *Pool) getProviderPriorities(useBackup bool) []int {
	p.providersMutex.RLock()
	defer p.providersMutex.RUnlock()
	priorities := make([]int, 0, len(p.providers))
	for _, provider := range p.providers {
		if provider.isBackup != useBackup {
			continue
		}
		if !slices.Contains(priorities, provider.priority) {
			priorities = append(priorities, provider.priority)
		}
	}
	slices.Sort(priorities)
	return priorities
}

// providerExcluder creates its maps on first write, as most fetches succeed
// on the first provider they try.
type providerExcluder struct {
	capacity int
	excluded map[string]struct{}
	failed   map[string]int      // track failures per provider to determine when to exclude
	tried    map[string]struct{} // for round-robin: track providers tried in current cycle
}

func (ex *providerExcluder) IsExcluded(providerId string) bool {
	if _, ok := ex.excluded[providerId]; ok {
		return true
	}
	if _, ok := ex.tried[providerId]; ok {
		return true
	}
	return false
}

func (ex *providerExcluder) markExcluded(providerId string) {
	if ex.excluded == nil {
		ex.excluded = make(map[string]struct{}, ex.capacity)
	}
	ex.excluded[providerId] = struct{}{}
}

func (ex *providerExcluder) markFailed(providerId string) {
	if ex.failed == nil {
		ex.failed = map[string]int{}
	}
	ex.failed[providerId]++
	if ex.failed[providerId] >= maxConnectionFailuresPerProvider {
		ex.markExcluded(providerId)
	}
}

func (ex *providerExcluder) markTried(providerId string) {
	if ex.tried == nil {
		ex.tried = map[string]struct{}{}
	}
	ex.tried[providerId] = struct{}{}
}

func (ex *providerExcluder) failureCount(providerId string) int {
	return ex.failed[providerId]
}

func (ex *providerExcluder) excludedProviderCount() int {
	return len(ex.excluded)
}

func (ex *providerExcluder) failedProviderCount() int {
	return len(ex.failed)
}

func (ex *providerExcluder) triedProviderCount() int {
	return len(ex.tried)
}

func (ex *providerExcluder) clearTried() {
	clear(ex.tried)
}

func newProviderExcluder(capacity int) *providerExcluder {
	return &providerExcluder{capacity: capacity}
}

// logEnabled reports whether records at level are logged, so that a caller
// can skip building the arguments of a record that would be dropped. Every
// logger.Logger writes through the default slog handler.
func logEnabled(level logger.Level) bool {
	return slog.Default().Enabled(context.Background(), level)
}

func (p *Pool) fetchSegment(ctx context.Context, segment *nzb.Segment, groups []string) (*SegmentData, error) {
	messageId := segment.MessageId
	if cachedData, ok := p.segmentCache.Get(messageId); ok {
		p.Log.Trace("fetch segment - cache hit", "segment_num", segment.Number, "message_id", messageId, "size", len(cachedData.Body))
		return &cachedData, nil
	}

	fetch := func(ctx context.Context) (*SegmentData, error) {
		errs := []error{}
		useBackup := false
		priorities := p.getProviderPriorities(useBackup)
		priorityIdx := 0
		currPriority := 0
		if len(priorities) > 0 {
			currPriority = priorities[0]
		}

		var anyArticleNotFound bool // track if any provider returned article not found

		excluder := newProviderExcluder(len(p.providers))

		for {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}

			if excluder.excludedProviderCount() > 0 || priorityIdx > 0 || useBackup {
				p.Log.Trace("fetch segment - retry", "segment_num", segment.Number, "message_id", messageId, "excluded_providers", excluder.excludedProviderCount(), "failed_providers", excluder.failedProviderCount(), "tried_providers", excluder.triedProviderCount(), "curr_priority", currPriority, "use_backup", useBackup)
			}

			var conn *nntp.PooledConnection
			var err error

			conn, err = p.GetConnection(ctx, excluder, currPriority, useBackup)
			// All providers tried in this cycle? Reset tried providers and allow retries
			if errors.Is(err, ErrNoProvidersAvailable) && excluder.triedProviderCount() > 0 {
				excluder.clearTried()
				conn, err = p.GetConnection(ctx, excluder, currPriority, useBackup)
			}
			if err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					return nil, err
				}
				if errors.Is(err, ErrNoProvidersAvailable) {
					if priorityIdx+1 < len(priorities) {
						priorityIdx++
						currPriority = priorities[priorityIdx]
						p.Log.Trace("fetch segment - expanding to lower priority", "segment_num", segment.Number, "message_id", messageId, "new_priority", currPriority, "use_backup", useBackup)
						continue
					}
					if !useBackup && anyArticleNotFound {
						useBackup = true
						priorities = p.getProviderPriorities(useBackup)
						priorityIdx = 0
						currPriority = 0
						if len(priorities) > 0 {
							currPriority = priorities[0]
						}
						p.Log.Trace("fetch segment - switching to backup providers", "segment_num", segment.Number, "message_id", messageId)
						continue
					}
					errs = append(errs, err)
					break
				}
				errs = append(errs, err)
				p.Log.Warn("fetch segment - failed to get connection", "error", err, "segment_num", segment.Number, "message_id", messageId)
				break
			}

			p.Log.Trace("fetch segment - connection acquired", "segment_num", segment.Number, "message_id", messageId, "provider_id", conn.ProviderId(), "use_backup", useBackup)

			fetchStart := time.Now()
			article, err := conn.Body("<" + messageId + ">")
			if err != nil {
				// The caller's context ended while a dropped connection was
				// being replaced; this is not a provider failure.
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					conn.Destroy()
					return nil, err
				}
				errs = append(errs, err)
				if isArticleNotFoundError(err) {
					providerId := conn.ProviderId()
					if nzbHash, ok := ctx.Value(NZBHashContextKey).(string); ok {
						usenet_stats.Record(usenet_stats.EventNameArticleNotFound, nzbHash, providerId, messageId, 0, 0)
					}
					conn.Release()
					anyArticleNotFound = true
					excluder.markExcluded(providerId)
					p.Log.Trace("fetch segment - article not found", "segment_num", segment.Number, "message_id", messageId, "provider_id", providerId)
					continue
				}

				providerId := conn.ProviderId()
				conn.Destroy()
				if nzbHash, ok := ctx.Value(NZBHashContextKey).(string); ok {
					usenet_stats.Record(usenet_stats.EventNameConnectionError, nzbHash, providerId, messageId, 0, 0)
				}
				excluder.markFailed(providerId)
				excluder.markTried(providerId)
				p.Log.Warn("fetch segment - failed to get body", "error", err, "segment_num", segment.Number, "message_id", messageId, "provider_id", providerId, "failure_count", excluder.failureCount(providerId))
				continue
			}

			p.Log.Trace("fetch segment - got body", "segment_num", segment.Number, "message_id", messageId, "provider_id", conn.ProviderId())

			decoder := NewYEncDecoder(article.Body)
			data, err := decoder.ReadAll()
			fetchDuration := time.Since(fetchStart)

			// End the response before the connection goes back to the pool,
			// so that its next user does not wait for this segment to be
			// stored.
			decoder.Close()

			if err != nil {
				// The body may be left partly unread, which puts the
				// connection out of step with the server.
				conn.Destroy()
				errs = append(errs, err)
				p.Log.Warn("fetch segment - failed to decode", "error", err, "segment_num", segment.Number, "message_id", messageId)
				break
			}

			conn.Release()

			segmentData := data.ToSegmentData()
			bodySize := segment.Bytes
			if bodySize == 0 {
				bodySize = int64(len(segmentData.Body))
			}
			providerId := conn.ProviderId()
			if nzbHash, ok := ctx.Value(NZBHashContextKey).(string); ok {
				usenet_stats.Record(usenet_stats.EventNameSegmentFetched, nzbHash, providerId, messageId, fetchDuration, bodySize)
			}

			p.Log.Debug("fetch segment - decoded body", "segment_num", segment.Number, "message_id", messageId, "decoded_size", len(segmentData.Body))

			p.segmentCache.Set(messageId, segmentData)

			return &segmentData, nil
		}

		allArticleNotFound := len(errs) > 0
		for _, e := range errs {
			if e != nil && !isArticleNotFoundError(e) && !errors.Is(e, ErrNoProvidersAvailable) {
				allArticleNotFound = false
				break
			}
		}
		retryErr := errors.Join(errs...)
		if allArticleNotFound {
			return nil, fmt.Errorf("%w: failed to fetch segment %d <%s> after retries: %s", ErrArticleNotFound, segment.Number, messageId, retryErr.Error())
		}
		return nil, fmt.Errorf("failed to fetch segment %d <%s> after retries: %w", segment.Number, messageId, retryErr)
	}

	p.fetchesMutex.Lock()
	f := p.fetches[messageId]
	if f == nil {
		// detached from the first requester's cancellation: other requesters may be waiting on this fetch
		fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sharedSegmentFetchTimeout)
		f = &segmentFetch{done: make(chan struct{}), cancel: cancel}
		if p.fetches == nil {
			p.fetches = map[string]*segmentFetch{}
		}
		p.fetches[messageId] = f
		go func() {
			defer func() {
				// a panic must not take the process down: it no longer runs on a request goroutine
				if perr, stack := util.HandlePanic(recover(), true); perr != nil {
					p.Log.Error("fetch segment - panic", "error", perr, "stack", stack, "segment_num", segment.Number, "message_id", messageId)
					f.err = fmt.Errorf("failed to fetch segment %d <%s>: panic: %w", segment.Number, messageId, perr)
				}
				p.fetchesMutex.Lock()
				p.dropFetch(messageId, f)
				p.fetchesMutex.Unlock()
				cancel()
				close(f.done)
			}()
			f.data, f.err = fetch(fetchCtx)
		}()
	}
	f.waiters++
	p.fetchesMutex.Unlock()

	select {
	case <-f.done:
		return f.data, f.err
	case <-ctx.Done():
		p.fetchesMutex.Lock()
		f.waiters--
		if f.waiters == 0 {
			// last requester left: stop the fetch, and let a later requester start a fresh one
			p.dropFetch(messageId, f)
			f.cancel()
		}
		p.fetchesMutex.Unlock()
		return nil, ctx.Err()
	}
}

// dropFetch removes f from the in-flight fetches, unless a newer fetch already replaced it.
// The caller must hold fetchesMutex.
func (p *Pool) dropFetch(messageId string, f *segmentFetch) {
	if p.fetches[messageId] == f {
		delete(p.fetches, messageId)
	}
}

func (p *Pool) Close() {
	p.providersMutex.Lock()
	defer p.providersMutex.Unlock()

	for _, provider := range p.providers {
		provider.Close()
	}
}

func (p *Pool) addProvider(provider *ProviderConfig) error {
	if provider.Log == nil {
		provider.Log = p.Log.With("id", provider.Id())
	}

	pool, err := nntp.NewPool(&provider.PoolConfig)
	if err != nil {
		return err
	}

	pPool := &providerPool{
		Pool:     pool,
		priority: provider.Priority,
		isBackup: provider.IsBackup,
	}

	p.verifyProvider(pPool)

	p.providers = append(p.providers, pPool)

	return nil
}

func (p *Pool) maxPrimaryProviderConnections() int {
	p.providersMutex.RLock()
	defer p.providersMutex.RUnlock()
	maxConnections := 0
	for _, provider := range p.providers {
		if provider.isBackup {
			continue
		}
		maxConnections += int(provider.MaxSize())
	}
	return maxConnections
}

func (p *Pool) AddProvider(provider *ProviderConfig) error {
	p.providersMutex.Lock()
	defer p.providersMutex.Unlock()

	p.addProvider(provider)
	p.Log.Info("provider added", "id", provider.Id())
	return nil
}

func (p *Pool) RemoveProvider(serverId string) {
	p.providersMutex.Lock()
	defer p.providersMutex.Unlock()

	for i, provider := range p.providers {
		if provider.Id() == serverId {
			provider.Close()
			p.providers = slices.Delete(p.providers, i, i+1)
			p.Log.Info("provider removed", "id", serverId)
			return
		}
	}
}

func (p *Pool) CountProviders() int {
	p.providersMutex.RLock()
	defer p.providersMutex.RUnlock()
	return len(p.providers)
}

func (p *Pool) HasProvider(serverId string) bool {
	p.providersMutex.RLock()
	defer p.providersMutex.RUnlock()

	for _, provider := range p.providers {
		if provider.Id() == serverId {
			return true
		}
	}
	return false
}

func (p *Pool) HasActiveConnections() bool {
	p.providersMutex.RLock()
	defer p.providersMutex.RUnlock()

	for _, provider := range p.providers {
		if provider.Stat().AcquiredResources() > 0 {
			return true
		}
	}
	return false
}

func (p *Pool) GetAcquiredConnectionCount(providerId string) int {
	p.providersMutex.RLock()
	defer p.providersMutex.RUnlock()

	for _, provider := range p.providers {
		if provider.Id() == providerId {
			return int(provider.Stat().AcquiredResources())
		}
	}
	return 0
}

type ProviderInfo struct {
	ID                string         `json:"id"`
	State             nntp.PoolState `json:"state"`
	Priority          int            `json:"priority"`
	IsBackup          bool           `json:"is_backup"`
	MaxConnections    int            `json:"max_connections"`
	TotalConnections  int            `json:"total_connections"`
	ActiveConnections int            `json:"active_connections"`
	IdleConnections   int            `json:"idle_connections"`
}

type PoolInfo struct {
	TotalProviders    int            `json:"total_providers"`
	MaxConnections    int            `json:"max_connections"`
	ActiveConnections int            `json:"active_connections"`
	IdleConnections   int            `json:"idle_connections"`
	Providers         []ProviderInfo `json:"providers"`
}

func (p *Pool) GetPoolInfo() PoolInfo {
	p.providersMutex.RLock()
	defer p.providersMutex.RUnlock()

	for _, provider := range p.providers {
		if provider.IsOnline() {
			provider.PurgeStaleIdles()
		}
	}

	info := PoolInfo{
		Providers: make([]ProviderInfo, 0, len(p.providers)),
	}

	for _, provider := range p.providers {
		stat := provider.Stat()

		pi := ProviderInfo{
			ID:                provider.Id(),
			State:             provider.GetState(),
			Priority:          provider.priority,
			IsBackup:          provider.isBackup,
			MaxConnections:    int(provider.MaxSize()),
			TotalConnections:  int(stat.TotalResources()),
			ActiveConnections: int(stat.AcquiredResources()),
			IdleConnections:   int(stat.IdleResources()),
		}

		if provider.IsOnline() {
			info.MaxConnections += pi.MaxConnections
			info.ActiveConnections += pi.ActiveConnections
			info.IdleConnections += pi.IdleConnections
		}
		info.Providers = append(info.Providers, pi)
	}

	info.TotalProviders = len(info.Providers)

	return info
}
