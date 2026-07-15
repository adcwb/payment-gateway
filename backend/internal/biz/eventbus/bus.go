// Package eventbus is the outbound merchant-webhook event bus — a direct
// port of ai-gateway's internal/biz/eventbus (durable log + per-sink cursor +
// backoff), dependency-free with respect to internal/biz like that package.
// docs/design/05-webhooks-and-eventbus.md.
package eventbus

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/adcwb/payment-gateway/internal/data/model"
)

// Sink delivers a batch of events somewhere (webhook HTTP POST, a queue, ...).
// A failed Deliver call pauses that sink's cursor advance until the next poll.
type Sink interface {
	Name() string
	Deliver(ctx context.Context, eventType, merchantID string, payload []byte) error
}

type pendingEvent struct {
	eventType  string
	merchantID string
	payload    []byte
}

// Bus buffers Publish calls into a channel, persists them durably in
// pay_event_log via one writer goroutine, and lets each registered Sink poll
// forward from its own saved cursor. Bus owns its own lifecycle context
// (rather than taking one from each RegisterSink caller) specifically so
// Close can actually stop every sink poller it started — see Close's doc
// comment for why this matters on shutdown.
type Bus struct {
	db     *gorm.DB
	logger *log.Helper
	ch     chan pendingEvent

	// closeMu guards the send in Publish against a concurrent close(ch) in
	// Close: sending on a closed channel panics even inside a select with a
	// default case (the default only fires when a send would *block*, not
	// when it would panic), so Publish and the act of closing ch must be
	// mutually exclusive. Publish takes RLock (many concurrent publishers
	// may proceed together); Close takes Lock, which waits for every
	// in-flight Publish to finish before it's safe to close(ch).
	closeMu sync.RWMutex
	closed  bool

	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	closeOnce sync.Once
}

func NewBus(db *gorm.DB, logger log.Logger) *Bus {
	ctx, cancel := context.WithCancel(context.Background())
	b := &Bus{db: db, logger: log.NewHelper(logger), ch: make(chan pendingEvent, 256), ctx: ctx, cancel: cancel}
	b.wg.Add(1)
	go b.writeLoop()
	return b
}

// Publish is non-blocking: a full queue drops the event with a warning log
// (fail-open on economics — an outbound webhook notification is not a
// payment-safety guarantee, the ledger and payment intent status are).
func (b *Bus) Publish(eventType, merchantID string, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		b.logger.Warnf("eventbus: marshal payload failed type=%s err=%v", eventType, err)
		return
	}
	b.closeMu.RLock()
	defer b.closeMu.RUnlock()
	if b.closed {
		b.logger.Warnf("eventbus: publish after close, dropping event type=%s merchant=%s", eventType, merchantID)
		return
	}
	select {
	case b.ch <- pendingEvent{eventType: eventType, merchantID: merchantID, payload: raw}:
	default:
		b.logger.Warnf("eventbus: queue full, dropping event type=%s merchant=%s", eventType, merchantID)
	}
}

func (b *Bus) writeLoop() {
	defer b.wg.Done()
	// Ranges until b.ch is closed by Close, which happens after Publish
	// callers have (by construction of the app shutdown order) stopped
	// calling Publish — draining whatever is already buffered rather than
	// abandoning it is the whole point of doing this instead of just
	// letting the process die with events sitting in the channel.
	for e := range b.ch {
		row := &model.PayEventLog{EventType: e.eventType, MerchantID: e.merchantID, Payload: datatypes.JSON(e.payload)}
		if err := b.db.Create(row).Error; err != nil {
			b.logger.Warnf("eventbus: persist event failed type=%s err=%v", e.eventType, err)
		}
	}
}

// RegisterSink starts a background poller for s, ticking every interval,
// tied to the Bus's own lifecycle (stopped by Close, not by a per-call ctx).
func (b *Bus) RegisterSink(s Sink, interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-b.ctx.Done():
				return
			case <-ticker.C:
				b.deliverPending(b.ctx, s)
			}
		}
	}()
}

// Close stops accepting new sink-poll ticks, lets the write-loop drain
// whatever is already buffered in the Publish channel, and waits (bounded by
// ctx) for both to finish. Wire this into kratos.AfterStop specifically, not
// BeforeStop — it must run after the HTTP/gRPC servers have already stopped
// accepting and draining requests, so no goroutine can still be calling
// Publish() concurrently with the close(b.ch) below (which would panic on a
// send to a closed channel). Without this, a batch of events Published just
// before the process exits sits in an in-memory channel that's never
// flushed to pay_event_log, silently dropping outbound webhook
// notifications the caller believed had already been queued durably.
func (b *Bus) Close(ctx context.Context) error {
	b.closeOnce.Do(func() {
		b.closeMu.Lock()
		b.closed = true
		close(b.ch)
		b.closeMu.Unlock()
		b.cancel()
	})
	done := make(chan struct{})
	go func() {
		b.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (b *Bus) deliverPending(ctx context.Context, s Sink) {
	var cursor model.PayEventCursor
	if err := b.db.WithContext(ctx).Where(model.PayEventCursor{SinkName: s.Name()}).
		FirstOrCreate(&cursor, model.PayEventCursor{SinkName: s.Name()}).Error; err != nil {
		b.logger.Warnf("eventbus: load cursor failed sink=%s err=%v", s.Name(), err)
		return
	}
	var rows []model.PayEventLog
	if err := b.db.WithContext(ctx).Where("id > ?", cursor.CursorID).Order("id asc").Limit(50).Find(&rows).Error; err != nil {
		b.logger.Warnf("eventbus: load pending events failed sink=%s err=%v", s.Name(), err)
		return
	}
	for _, row := range rows {
		if err := s.Deliver(ctx, row.EventType, row.MerchantID, row.Payload); err != nil {
			b.logger.Warnf("eventbus: sink %s delivery failed id=%d err=%v", s.Name(), row.ID, err)
			return // stop here; retried next tick — cursor only advances on success
		}
		cursor.CursorID = row.ID
		if err := b.db.WithContext(ctx).Save(&cursor).Error; err != nil {
			b.logger.Warnf("eventbus: save cursor failed sink=%s err=%v", s.Name(), err)
			return
		}
	}
}
