package eventbus

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"

	"github.com/adcwb/payment-gateway/internal/data/model"
)

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(strings.TrimRight(string(p), "\n"))
	return len(p), nil
}

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: gormLogger.Default.LogMode(gormLogger.Silent)})
	if err != nil {
		t.Fatalf("sqlite: %v", err)
	}
	if sqlDB, derr := db.DB(); derr == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := db.AutoMigrate(&model.PayEventLog{}, &model.PayEventCursor{}, &model.PayMerchantWebhookEndpoint{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// fakeSink records every delivered event and can be told to fail the next N
// deliveries, to exercise the "pause cursor advance on failure" behavior.
type fakeSink struct {
	mu        sync.Mutex
	name      string
	failNext  int
	delivered []string // eventType values, in delivery order
}

func (s *fakeSink) Name() string { return s.name }

func (s *fakeSink) Deliver(_ context.Context, eventType, _ string, _ []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failNext > 0 {
		s.failNext--
		return errors.New("simulated delivery failure")
	}
	s.delivered = append(s.delivered, eventType)
	return nil
}

func (s *fakeSink) deliveredEvents() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.delivered))
	copy(out, s.delivered)
	return out
}

func TestBus_PublishPersistsEvent(t *testing.T) {
	db := newTestDB(t)
	bus := NewBus(db, log.NewStdLogger(testWriter{t}))
	bus.Publish("payment.captured", "mch_1", map[string]string{"id": "pi_1"})

	// Publish hands off to an async writer goroutine — poll briefly rather
	// than assume it has landed synchronously.
	deadline := time.Now().Add(2 * time.Second)
	var count int64
	for time.Now().Before(deadline) {
		db.Model(&model.PayEventLog{}).Count(&count)
		if count > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if count != 1 {
		t.Fatalf("expected 1 persisted event, got %d", count)
	}
	var row model.PayEventLog
	db.First(&row)
	if row.EventType != "payment.captured" || row.MerchantID != "mch_1" {
		t.Errorf("unexpected persisted row: %+v", row)
	}
}

func TestBus_DeliverPending_AdvancesCursorOnSuccess(t *testing.T) {
	db := newTestDB(t)
	bus := NewBus(db, log.NewStdLogger(testWriter{t}))
	ctx := context.Background()

	db.Create(&model.PayEventLog{EventType: "payment.captured", MerchantID: "mch_1"})
	db.Create(&model.PayEventLog{EventType: "payment.failed", MerchantID: "mch_1"})

	sink := &fakeSink{name: "test-sink"}
	bus.deliverPending(ctx, sink)

	if got := sink.deliveredEvents(); len(got) != 2 || got[0] != "payment.captured" || got[1] != "payment.failed" {
		t.Fatalf("expected both events delivered in order, got %v", got)
	}
	var cursor model.PayEventCursor
	db.Where("sink_name = ?", "test-sink").First(&cursor)
	if cursor.CursorID != 2 {
		t.Errorf("expected cursor to advance to 2, got %d", cursor.CursorID)
	}

	// A second poll with nothing new queued must not redeliver.
	bus.deliverPending(ctx, sink)
	if got := sink.deliveredEvents(); len(got) != 2 {
		t.Fatalf("expected no redelivery on an empty poll, got %v", got)
	}
}

func TestBus_Close_DrainsBufferedEventsAndStopsSinkPollers(t *testing.T) {
	db := newTestDB(t)
	bus := NewBus(db, log.NewStdLogger(testWriter{t}))

	sink := &fakeSink{name: "test-sink"}
	bus.RegisterSink(sink, 10*time.Millisecond)

	bus.Publish("payment.captured", "mch_1", map[string]string{"id": "pi_1"})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := bus.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// The event Published just before Close must have been written to
	// pay_event_log — Close's whole point is that it isn't silently lost.
	var count int64
	db.Model(&model.PayEventLog{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected the buffered event to be drained to pay_event_log, got count=%d", count)
	}

	// Publish after Close must not panic (send on a closed channel) — it
	// should be dropped like a full-queue Publish would be.
	bus.Publish("payment.failed", "mch_1", map[string]string{"id": "pi_2"})

	// A second Close must be a safe no-op (closeOnce).
	if err := bus.Close(ctx); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestBus_DeliverPending_PausesCursorOnFailure(t *testing.T) {
	db := newTestDB(t)
	bus := NewBus(db, log.NewStdLogger(testWriter{t}))
	ctx := context.Background()

	db.Create(&model.PayEventLog{EventType: "payment.captured", MerchantID: "mch_1"})
	db.Create(&model.PayEventLog{EventType: "payment.failed", MerchantID: "mch_1"})

	sink := &fakeSink{name: "test-sink", failNext: 1}
	bus.deliverPending(ctx, sink)

	// The first event failed, so delivery must stop there — the second event
	// (which would otherwise deliver fine) must not be skipped past it.
	if got := sink.deliveredEvents(); len(got) != 0 {
		t.Fatalf("expected zero successful deliveries after the first fails, got %v", got)
	}
	var cursor model.PayEventCursor
	db.Where("sink_name = ?", "test-sink").First(&cursor)
	if cursor.CursorID != 0 {
		t.Errorf("expected cursor to stay at 0 after a failed delivery, got %d", cursor.CursorID)
	}

	// Retrying (as the next tick would) should now succeed and deliver both,
	// in order, since failNext is already exhausted.
	bus.deliverPending(ctx, sink)
	if got := sink.deliveredEvents(); len(got) != 2 {
		t.Fatalf("expected retry to deliver both events, got %v", got)
	}
}
