package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/adcwb/payment-gateway/internal/data/model"
)

// LedgerUseCase is the append-only accounting log — mirrors ai-gateway's
// BillingManager ledger writes (docs/design/02-payment-lifecycle-and-ledger.md).
// Every entry carries an IdempotencyKey; a retried webhook or a duplicate
// settlement attempt is silently absorbed (INSERT ... ON CONFLICT DO NOTHING)
// rather than double-booking, exactly like ai-gateway's idempotent freeze/
// settle entries.
type LedgerUseCase struct {
	db     *gorm.DB
	logger *log.Helper
}

func NewLedgerUseCase(db *gorm.DB, logger log.Logger) *LedgerUseCase {
	return &LedgerUseCase{db: db, logger: log.NewHelper(logger)}
}

// Record appends one ledger entry, no-op if IdempotencyKey was already booked.
func (uc *LedgerUseCase) Record(ctx context.Context, entry *model.PayLedgerEntry) error {
	return uc.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "idempotency_key"}}, DoNothing: true}).
		Create(entry).Error
}

func (uc *LedgerUseCase) ListForPaymentIntent(ctx context.Context, paymentIntentID string) ([]model.PayLedgerEntry, error) {
	var items []model.PayLedgerEntry
	if err := uc.db.WithContext(ctx).Where("payment_intent_id = ?", paymentIntentID).Order("created_at asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
