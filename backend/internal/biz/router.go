package biz

import (
	"context"
	"math"
	mrand "math/rand/v2"
	"sort"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
)

// RouterManager selects a channel candidate chain and circuit-breaks failing
// channels — a direct port of ai-gateway's biz/router.go breaker state
// machine (docs/design/01-channel-adapters-and-routing.md), re-keyed by
// channel ID (string) instead of provider ID (uint) and simplified to a
// single weighted-random strategy (no least_latency/least_cost — P0 scope
// decision, see docs/design/01's ADR addendum). Breaker state lives in Redis
// so all gateway instances share one view; Redis loss fails OPEN (every
// channel considered healthy) per the same "fail open on economics, fail
// closed on security" principle ai-gateway follows — payment routing is an
// economic decision, not an authn one.
type RouterManager struct {
	rdb    *redis.Client
	logger *log.Helper
}

func NewRouterManager(rdb *redis.Client, logger log.Logger) *RouterManager {
	return &RouterManager{rdb: rdb, logger: log.NewHelper(logger)}
}

const (
	breakerFailThreshold  = 5
	breakerWindowSec      = 30
	breakerCooldownSec    = 30
	breakerProbeQuota     = 3
	breakerProbeSuccesses = 2

	breakerKeyPrefix = "pay:gw:cb:"
)

type AttemptOutcome string

const (
	AttemptSuccess        AttemptOutcome = "success"
	AttemptRetryableError AttemptOutcome = "retryable_error"
	AttemptFatalError     AttemptOutcome = "fatal_error"
)

const (
	BreakerStateClosed   = "closed"
	BreakerStateOpen     = "open"
	BreakerStateHalfOpen = "half_open"
)

// tryPassScript / reportResultScript are copied verbatim from ai-gateway's
// biz/router.go (same state machine, same field names) — only the Redis key
// prefix changes at the call site.
var tryPassScript = redis.NewScript(`
local key = KEYS[1]
local now = tonumber(ARGV[1])
local cooldown = tonumber(ARGV[2])
local probeQuota = tonumber(ARGV[3])
local state = redis.call('HGET', key, 'state')
if not state or state == 'closed' then
    return 1
end
if state == 'open' then
    local openedAt = tonumber(redis.call('HGET', key, 'opened_at') or '0')
    if now - openedAt < cooldown then
        return 0
    end
    redis.call('HSET', key, 'state', 'half_open', 'probe_inflight', 1, 'probe_ok', 0)
    return 2
end
local inflight = tonumber(redis.call('HGET', key, 'probe_inflight') or '0')
if inflight < probeQuota then
    redis.call('HINCRBY', key, 'probe_inflight', 1)
    return 2
end
return 0
`)

var reportResultScript = redis.NewScript(`
local key = KEYS[1]
local ok = ARGV[1] == '1'
local now = tonumber(ARGV[2])
local windowSec = tonumber(ARGV[3])
local threshold = tonumber(ARGV[4])
local probeSuccesses = tonumber(ARGV[5])
local state = redis.call('HGET', key, 'state')
if not state then state = 'closed' end
local prevState = state

if state == 'half_open' then
    if ok then
        local okCount = tonumber(redis.call('HINCRBY', key, 'probe_ok', 1))
        if okCount >= probeSuccesses then
            redis.call('HSET', key, 'state', 'closed', 'fail_count', 0, 'window_start', now, 'probe_inflight', 0, 'probe_ok', 0)
            return {prevState, 'closed'}
        end
        return {prevState, 'half_open'}
    end
    redis.call('HSET', key, 'state', 'open', 'opened_at', now, 'probe_inflight', 0, 'probe_ok', 0)
    return {prevState, 'open'}
end

if state == 'open' then
    return {prevState, 'open'}
end

if ok then
    redis.call('HSET', key, 'fail_count', 0, 'window_start', now)
    return {prevState, 'closed'}
end
local windowStart = tonumber(redis.call('HGET', key, 'window_start') or '0')
local failCount = tonumber(redis.call('HGET', key, 'fail_count') or '0')
if now - windowStart > windowSec then
    failCount = 0
    redis.call('HSET', key, 'window_start', now)
end
failCount = failCount + 1
redis.call('HSET', key, 'fail_count', failCount)
if failCount >= threshold then
    redis.call('HSET', key, 'state', 'open', 'opened_at', now, 'probe_inflight', 0, 'probe_ok', 0)
    return {prevState, 'open'}
end
return {prevState, 'closed'}
`)

func breakerKey(channelID string) string { return breakerKeyPrefix + channelID }

// TryPass reports whether an attempt against channelID may proceed now.
// Redis failure ⇒ allow (fail open).
func (rm *RouterManager) TryPass(ctx context.Context, channelID string) bool {
	if rm.rdb == nil {
		return true
	}
	res, err := tryPassScript.Run(ctx, rm.rdb, []string{breakerKey(channelID)},
		time.Now().Unix(), breakerCooldownSec, breakerProbeQuota).Int()
	if err != nil {
		rm.logger.Warnf("router: TryPass Redis 不可用，失败开放 channelID=%s err=%v", channelID, err)
		return true
	}
	return res != 0
}

// ReportResult feeds the breaker after an attempt.
func (rm *RouterManager) ReportResult(ctx context.Context, channelID string, outcome AttemptOutcome) {
	if rm.rdb == nil {
		return
	}
	ok := "0"
	if outcome == AttemptSuccess {
		ok = "1"
	}
	res, err := reportResultScript.Run(ctx, rm.rdb, []string{breakerKey(channelID)},
		ok, time.Now().Unix(), breakerWindowSec, breakerFailThreshold, breakerProbeSuccesses).Result()
	if err != nil {
		rm.logger.Warnf("router: ReportResult 写入失败 channelID=%s err=%v", channelID, err)
		return
	}
	pair, isPair := res.([]interface{})
	if !isPair || len(pair) != 2 {
		return
	}
	prev, _ := pair[0].(string)
	newState, _ := pair[1].(string)
	if newState != prev {
		rm.logger.Warnf("router: 渠道熔断状态迁移 channelID=%s %s → %s reason=%s", channelID, prev, newState, outcome)
	}
}

// StateOf returns the current breaker state (closed/open/half_open).
func (rm *RouterManager) StateOf(ctx context.Context, channelID string) string {
	if rm.rdb == nil {
		return BreakerStateClosed
	}
	vals, err := rm.rdb.HMGet(ctx, breakerKey(channelID), "state", "opened_at").Result()
	if err != nil || len(vals) != 2 || vals[0] == nil {
		return BreakerStateClosed
	}
	state, _ := vals[0].(string)
	if state == "" {
		state = BreakerStateClosed
	}
	return state
}

// OrderCandidates takes an ordered channel-ID chain (from the matched
// RoutingRule) and reorders it: healthy channels first (weighted-random
// within that group via Efraimidis–Spirakis keys), breaker-open channels
// pushed to the end rather than dropped, so a request with no healthy
// candidate still makes one last-resort attempt.
func (rm *RouterManager) OrderCandidates(ctx context.Context, chain []string, weightOf func(channelID string) int) []string {
	type ranked struct {
		id      string
		sortKey float64
		open    bool
	}
	items := make([]ranked, 0, len(chain))
	for _, id := range chain {
		w := weightOf(id)
		if w <= 0 {
			w = 1
		}
		items = append(items, ranked{
			id:      id,
			sortKey: math.Pow(mrand.Float64(), 1.0/float64(w)),
			open:    rm.StateOf(ctx, id) == BreakerStateOpen,
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].open != items[j].open {
			return !items[i].open
		}
		return items[i].sortKey > items[j].sortKey
	})
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.id
	}
	return out
}

// IsRetryableStatus reports whether a channel call outcome justifies failing
// over to the next candidate in the chain, mirroring ai-gateway's retryable
// HTTP-status matrix but expressed against our own adapter Status strings.
func IsRetryableStatus(status string) bool {
	switch status {
	case "", "failed":
		return true
	}
	return false
}
