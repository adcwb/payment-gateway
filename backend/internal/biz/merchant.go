package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"

	"github.com/adcwb/payment-gateway/internal/data/model"
)

// MerchantUseCase manages merchants, stores, and the API keys used to
// authenticate PaymentService calls — mirrors ai-gateway's tenant.go.
type MerchantUseCase struct {
	db     *gorm.DB
	logger *log.Helper
}

func NewMerchantUseCase(db *gorm.DB, logger log.Logger) *MerchantUseCase {
	return &MerchantUseCase{db: db, logger: log.NewHelper(logger)}
}

func (uc *MerchantUseCase) CreateMerchant(ctx context.Context, name, defaultCountry, defaultCurrency string) (*model.PayMerchant, error) {
	if name == "" || defaultCountry == "" || defaultCurrency == "" {
		return nil, ErrMerchantInvalid
	}
	m := &model.PayMerchant{
		ID:              newID("mch"),
		Name:            name,
		DefaultCountry:  defaultCountry,
		DefaultCurrency: defaultCurrency,
		Enabled:         true,
	}
	if err := uc.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, err
	}
	return m, nil
}

func (uc *MerchantUseCase) GetMerchant(ctx context.Context, id string) (*model.PayMerchant, error) {
	var m model.PayMerchant
	if err := uc.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrMerchantNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (uc *MerchantUseCase) ListMerchants(ctx context.Context, page, pageSize int) ([]model.PayMerchant, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}
	var items []model.PayMerchant
	var total int64
	q := uc.db.WithContext(ctx).Model(&model.PayMerchant{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("created_at desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (uc *MerchantUseCase) UpdateMerchant(ctx context.Context, id, name, defaultCountry, defaultCurrency string, enabled bool) (*model.PayMerchant, error) {
	m, err := uc.GetMerchant(ctx, id)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{"enabled": enabled}
	if name != "" {
		updates["name"] = name
	}
	if defaultCountry != "" {
		updates["default_country"] = defaultCountry
	}
	if defaultCurrency != "" {
		updates["default_currency"] = defaultCurrency
	}
	if err := uc.db.WithContext(ctx).Model(m).Updates(updates).Error; err != nil {
		return nil, err
	}
	return uc.GetMerchant(ctx, id)
}

// DeleteMerchant removes the merchant from every list/lookup (a GORM
// soft-delete — PayMerchant carries a DeletedAt column, so this is an UPDATE
// of deleted_at, not a DELETE FROM; existing payment intents, ledger
// entries, and audit rows referencing this merchant ID are never orphaned
// or dropped). It also revokes every API key the merchant holds: without
// that, a key issued before deletion would keep authenticating
// PaymentService calls (ResolveAPIKey only checks the key's own `enabled`
// column, never the parent merchant's existence) — a deleted merchant must
// not be able to keep transacting through a key nobody remembered to revoke.
func (uc *MerchantUseCase) DeleteMerchant(ctx context.Context, id string) error {
	if _, err := uc.GetMerchant(ctx, id); err != nil {
		return err
	}
	if err := uc.db.WithContext(ctx).Model(&model.PayAPIKey{}).
		Where("merchant_id = ?", id).Update("enabled", false).Error; err != nil {
		return err
	}
	res := uc.db.WithContext(ctx).Delete(&model.PayMerchant{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrMerchantNotFound
	}
	return nil
}

func (uc *MerchantUseCase) CreateStore(ctx context.Context, merchantID, name, country string) (*model.PayStore, error) {
	if merchantID == "" || name == "" {
		return nil, ErrStoreInvalid
	}
	if _, err := uc.GetMerchant(ctx, merchantID); err != nil {
		return nil, err
	}
	s := &model.PayStore{ID: newID("str"), MerchantID: merchantID, Name: name, Country: country}
	if err := uc.db.WithContext(ctx).Create(s).Error; err != nil {
		return nil, err
	}
	return s, nil
}

func (uc *MerchantUseCase) GetStore(ctx context.Context, id string) (*model.PayStore, error) {
	var s model.PayStore
	if err := uc.db.WithContext(ctx).First(&s, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrStoreNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (uc *MerchantUseCase) ListStores(ctx context.Context, merchantID string) ([]model.PayStore, error) {
	var items []model.PayStore
	q := uc.db.WithContext(ctx)
	if merchantID != "" {
		q = q.Where("merchant_id = ?", merchantID)
	}
	if err := q.Order("created_at desc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// StoreCountry resolves the country to use for region/cross-border
// determination: the store's own country if set, else the merchant default.
func (uc *MerchantUseCase) StoreCountry(ctx context.Context, storeID string) (string, error) {
	store, err := uc.GetStore(ctx, storeID)
	if err != nil {
		return "", err
	}
	if store.Country != "" {
		return store.Country, nil
	}
	merchant, err := uc.GetMerchant(ctx, store.MerchantID)
	if err != nil {
		return "", err
	}
	return merchant.DefaultCountry, nil
}

// --- API keys ---------------------------------------------------------------

func (uc *MerchantUseCase) CreateAPIKey(ctx context.Context, merchantID, name string) (*model.PayAPIKey, string, error) {
	if merchantID == "" || name == "" {
		return nil, "", ErrAPIKeyInvalid
	}
	if _, err := uc.GetMerchant(ctx, merchantID); err != nil {
		return nil, "", err
	}
	plaintext, prefix, hash := newSecret("sk-pay-live")
	key := &model.PayAPIKey{
		ID:         newID("key"),
		MerchantID: merchantID,
		Name:       name,
		Prefix:     prefix,
		SecretHash: hash,
		Enabled:    true,
	}
	if err := uc.db.WithContext(ctx).Create(key).Error; err != nil {
		return nil, "", err
	}
	return key, plaintext, nil
}

func (uc *MerchantUseCase) ListAPIKeys(ctx context.Context, merchantID string) ([]model.PayAPIKey, error) {
	var items []model.PayAPIKey
	q := uc.db.WithContext(ctx)
	if merchantID != "" {
		q = q.Where("merchant_id = ?", merchantID)
	}
	if err := q.Order("created_at desc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (uc *MerchantUseCase) RevokeAPIKey(ctx context.Context, id string) error {
	res := uc.db.WithContext(ctx).Model(&model.PayAPIKey{}).Where("id = ?", id).Update("enabled", false)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrAPIKeyNotFound
	}
	return nil
}

// lastUsedAtThrottle bounds how often ResolveAPIKey persists last_used_at —
// every payment-plane call resolves an API key, so writing on every single
// call would be a write-amplification on the hot path (the same "hot path is
// sacred" principle ai-gateway's own key-resolution path follows).
const lastUsedAtThrottle = 5 * time.Minute

// ResolveAPIKey authenticates a merchant-facing PaymentService call: hash the
// bearer secret, look up the matching enabled key. Mirrors ai-gateway's
// virtual-key SHA-256 lookup (middleware/virtual_key_auth.go).
func (uc *MerchantUseCase) ResolveAPIKey(ctx context.Context, secret string) (*model.PayAPIKey, error) {
	hash := hashSecret(secret)
	var key model.PayAPIKey
	if err := uc.db.WithContext(ctx).Where("secret_hash = ? AND enabled = ?", hash, true).First(&key).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrAPIKeyInvalid
		}
		return nil, err
	}
	uc.touchLastUsed(key.ID, key.LastUsedAt)
	return &key, nil
}

// touchLastUsed writes last_used_at at most once per lastUsedAtThrottle
// window, off the request's own goroutine, so a burst of calls on the same
// key pays for one write instead of one per request.
func (uc *MerchantUseCase) touchLastUsed(keyID string, lastUsedAt *time.Time) {
	if lastUsedAt != nil && time.Since(*lastUsedAt) < lastUsedAtThrottle {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		now := time.Now()
		if err := uc.db.WithContext(ctx).Model(&model.PayAPIKey{}).Where("id = ?", keyID).Update("last_used_at", &now).Error; err != nil {
			uc.logger.Warnf("merchant: last_used_at update failed keyID=%s err=%v", keyID, err)
		}
	}()
}
