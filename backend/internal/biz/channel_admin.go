package biz

import (
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/adcwb/payment-gateway/internal/biz/channel"
	"github.com/adcwb/payment-gateway/internal/data/model"
	"github.com/adcwb/payment-gateway/internal/pkg"
)

// ChannelUseCase manages Payment Channels (configured PSP/acquirer/wallet/
// crypto processor accounts) — mirrors ai-gateway's provider.go. Credentials
// are AES-256-GCM encrypted at rest; DecryptedConfig is the only place they
// are ever brought back to plaintext, and only in memory for one adapter call.
//
// Depends on RoutingUseCase (delete-guard only) — a one-way dependency.
// RoutingUseCase never depends back on ChannelUseCase; its own chain
// validation reads PayChannel rows directly (routing_admin.go), keeping the
// two use-cases acyclic.
type ChannelUseCase struct {
	db            *gorm.DB
	registry      *channel.Registry
	routing       *RoutingUseCase
	encryptionKey []byte
	logger        *log.Helper
}

func NewChannelUseCase(db *gorm.DB, registry *channel.Registry, routing *RoutingUseCase, encryptionKey []byte, logger log.Logger) *ChannelUseCase {
	return &ChannelUseCase{db: db, registry: registry, routing: routing, encryptionKey: encryptionKey, logger: log.NewHelper(logger)}
}

// ChannelCreateInput mirrors CreateChannelRequest — every field is a plain
// value; Create always sets the whole row.
type ChannelCreateInput struct {
	MerchantID              string
	Name                    string
	Kind                    string
	SandboxMode             bool
	SupportedMethods        []string
	SupportedRegions        []string
	SupportedCurrencies     []string
	SupportsCrossBorder     bool
	SupportedIssuingRegions []string
	Weight                  int
	Credentials             map[string]string
}

// ChannelUpdateInput mirrors UpdateChannelRequest's proto3 field-presence
// semantics (design doc Part II §12): scalar fields are pointers, nil =
// unchanged; repeated capability fields are empty-means-unchanged (clearing
// a capability list to empty is not expressible — an empty supported_methods
// would make the channel unroutable); Credentials is a per-key merge, never
// a blind replace (§13).
type ChannelUpdateInput struct {
	Name                    *string
	Enabled                 *bool
	SandboxMode             *bool
	SupportedMethods        []string
	SupportedRegions        []string
	SupportedCurrencies     []string
	SupportsCrossBorder     *bool
	SupportedIssuingRegions []string
	Weight                  *int32
	Credentials             map[string]string
}

func (uc *ChannelUseCase) CreateChannel(ctx context.Context, in ChannelCreateInput) (*model.PayChannel, error) {
	if in.Name == "" || in.Kind == "" {
		return nil, ErrChannelInvalid
	}
	adapter, ok := uc.registry.Get(in.Kind)
	if !ok {
		return nil, ErrChannelKindUnknown
	}
	meta := adapter.Metadata()
	if err := validateCredentialFields(meta.CredentialFields, in.Credentials); err != nil {
		return nil, err
	}
	if err := validateCapabilitySubset(meta.MaxCapabilities, in.SupportedMethods, in.SupportedRegions, in.SupportedCurrencies, in.SupportedIssuingRegions); err != nil {
		return nil, err
	}

	ch := &model.PayChannel{
		ID:                  newID("ch"),
		MerchantID:          in.MerchantID,
		Name:                in.Name,
		Kind:                in.Kind,
		Enabled:             true,
		SandboxMode:         in.SandboxMode,
		SupportsCrossBorder: in.SupportsCrossBorder,
		Weight:              weightOrDefault(int(in.Weight)),
	}
	if err := setCapabilityFields(ch, in.SupportedMethods, in.SupportedRegions, in.SupportedCurrencies, in.SupportedIssuingRegions); err != nil {
		return nil, err
	}
	if len(in.Credentials) > 0 {
		enc, err := uc.encryptCredentials(in.Credentials)
		if err != nil {
			return nil, err
		}
		ch.CredentialsEncrypted = enc
		now := time.Now()
		ch.CredentialsUpdatedAt = &now
	}
	if err := uc.db.WithContext(ctx).Create(ch).Error; err != nil {
		return nil, err
	}
	return ch, nil
}

func (uc *ChannelUseCase) UpdateChannel(ctx context.Context, id string, in ChannelUpdateInput) (*model.PayChannel, error) {
	ch, err := uc.GetChannel(ctx, id)
	if err != nil {
		return nil, err
	}
	adapter, ok := uc.registry.Get(ch.Kind)
	if !ok {
		return nil, ErrChannelKindUnknown
	}
	meta := adapter.Metadata()

	if in.Name != nil && *in.Name != "" {
		ch.Name = *in.Name
	}
	if in.Enabled != nil {
		ch.Enabled = *in.Enabled
	}
	if in.SandboxMode != nil {
		ch.SandboxMode = *in.SandboxMode
	}
	if in.SupportsCrossBorder != nil {
		ch.SupportsCrossBorder = *in.SupportsCrossBorder
	}
	if in.Weight != nil && *in.Weight > 0 {
		ch.Weight = int(*in.Weight)
	}

	methods, regions, currencies, issuing := decodeCapabilityFields(ch)
	if len(in.SupportedMethods) > 0 {
		methods = in.SupportedMethods
	}
	if len(in.SupportedRegions) > 0 {
		regions = in.SupportedRegions
	}
	if len(in.SupportedCurrencies) > 0 {
		currencies = in.SupportedCurrencies
	}
	if len(in.SupportedIssuingRegions) > 0 {
		issuing = in.SupportedIssuingRegions
	}
	if err := validateCapabilitySubset(meta.MaxCapabilities, methods, regions, currencies, issuing); err != nil {
		return nil, err
	}
	if err := setCapabilityFields(ch, methods, regions, currencies, issuing); err != nil {
		return nil, err
	}

	if len(in.Credentials) > 0 {
		merged, err := uc.mergeCredentials(ch, in.Credentials)
		if err != nil {
			return nil, err
		}
		if err := validateCredentialFields(meta.CredentialFields, merged); err != nil {
			return nil, err
		}
		enc, err := uc.encryptCredentials(merged)
		if err != nil {
			return nil, err
		}
		ch.CredentialsEncrypted = enc
		now := time.Now()
		ch.CredentialsUpdatedAt = &now
	}
	if err := uc.db.WithContext(ctx).Save(ch).Error; err != nil {
		return nil, err
	}
	return ch, nil
}

// DeleteChannel refuses to delete a channel still referenced by a routing
// rule or by payment history — steering the admin to disable instead in the
// latter case, since soft-deleting a channel with history degrades
// channel-name resolution on the Transactions page (design doc Part II §16).
func (uc *ChannelUseCase) DeleteChannel(ctx context.Context, id string) error {
	refs, err := uc.routing.RulesReferencingChannel(ctx, id)
	if err != nil {
		return err
	}
	if len(refs) > 0 {
		b, _ := json.Marshal(refs)
		return ErrChannelInUse.WithMetadata(map[string]string{"referencingRules": string(b)})
	}
	var historyCount int64
	if err := uc.db.WithContext(ctx).Model(&model.PayPaymentIntent{}).Where("channel_id = ?", id).Limit(1).Count(&historyCount).Error; err != nil {
		return err
	}
	if historyCount > 0 {
		return ErrChannelHasHistory
	}
	res := uc.db.WithContext(ctx).Delete(&model.PayChannel{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrChannelNotFound
	}
	return nil
}

func (uc *ChannelUseCase) GetChannel(ctx context.Context, id string) (*model.PayChannel, error) {
	var ch model.PayChannel
	if err := uc.db.WithContext(ctx).First(&ch, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrChannelNotFound
		}
		return nil, err
	}
	return &ch, nil
}

// ListChannels returns every platform-level channel (merchant_id empty) plus
// merchantID's own channels, when merchantID is set; all channels otherwise.
func (uc *ChannelUseCase) ListChannels(ctx context.Context, merchantID string) ([]model.PayChannel, error) {
	var items []model.PayChannel
	q := uc.db.WithContext(ctx)
	if merchantID != "" {
		q = q.Where("merchant_id = ? OR merchant_id = ''", merchantID)
	}
	if err := q.Order("weight desc, created_at desc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// GetChannelsByIDs batch-loads a routing candidate chain in one query
// instead of one GetChannel call per candidate — used by
// PaymentUseCase.ConfirmPaymentIntent, whose candidate chain is otherwise
// looked up twice per channel (once to weight-sort, once in the attempt
// loop). Missing IDs are simply absent from the returned map.
func (uc *ChannelUseCase) GetChannelsByIDs(ctx context.Context, ids []string) (map[string]*model.PayChannel, error) {
	out := make(map[string]*model.PayChannel, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var items []model.PayChannel
	if err := uc.db.WithContext(ctx).Where("id IN ?", ids).Find(&items).Error; err != nil {
		return nil, err
	}
	for i := range items {
		out[items[i].ID] = &items[i]
	}
	return out, nil
}

// DecryptedConfig brings a channel's credentials back to plaintext for
// exactly one adapter call.
func (uc *ChannelUseCase) DecryptedConfig(ch *model.PayChannel) (channel.Config, error) {
	cfg := channel.Config{SandboxMode: ch.SandboxMode, Credentials: map[string]string{}}
	if ch.CredentialsEncrypted == "" {
		return cfg, nil
	}
	plain, err := pkg.DecryptAES(ch.CredentialsEncrypted, uc.encryptionKey)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal([]byte(plain), &cfg.Credentials); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// ConfiguredCredentialKeys decrypts a channel's credential blob just far
// enough to report which keys are set — never the values. Backs the
// console's "configured ✓ / not set" per-field badge (design doc Part II
// §13); secrets stay write-only everywhere else.
func (uc *ChannelUseCase) ConfiguredCredentialKeys(ch *model.PayChannel) ([]string, error) {
	cfg, err := uc.DecryptedConfig(ch)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(cfg.Credentials))
	for k := range cfg.Credentials {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys, nil
}

func (uc *ChannelUseCase) Adapter(ch *model.PayChannel) (channel.Adapter, bool) {
	return uc.registry.Get(ch.Kind)
}

// Metadata returns the registered channel kind's static description —
// exposed for the ListChannelKinds RPC via the registry directly
// (internal/service/channel.go), and here for convenience where a channel
// row (rather than a bare kind string) is already at hand.
func (uc *ChannelUseCase) Metadata(kind string) (channel.Metadata, bool) {
	return uc.registry.Metadata(kind)
}

func (uc *ChannelUseCase) Registry() *channel.Registry { return uc.registry }

// Capabilities reads the channel's declared account-level capability bits
// back into the channel package's Capabilities struct, for routing candidate
// filtering. Distinct from the channel *kind*'s provider-level
// Metadata().MaxCapabilities ceiling (design doc Part II §8).
func (uc *ChannelUseCase) Capabilities(ch *model.PayChannel) channel.Capabilities {
	return channel.CapabilitiesFromJSON(ch.SupportedMethods, ch.SupportedRegions, ch.SupportedCurrencies, ch.SupportedIssuingRegions, ch.SupportsCrossBorder)
}

func (uc *ChannelUseCase) encryptCredentials(creds map[string]string) (string, error) {
	raw, err := json.Marshal(creds)
	if err != nil {
		return "", err
	}
	return pkg.EncryptAES(string(raw), uc.encryptionKey)
}

// mergeCredentials overlays submitted keys onto the channel's existing
// decrypted credential map: an empty-string value explicitly clears that
// key, an absent key is left untouched. This is the correctness fix for the
// old "any non-empty submission replaces the whole blob" contract, which was
// only safe behind a single JSON textarea — a per-field form rotating just
// one credential would otherwise silently wipe every other one (design doc
// Part II §13).
func (uc *ChannelUseCase) mergeCredentials(ch *model.PayChannel, submitted map[string]string) (map[string]string, error) {
	existing := map[string]string{}
	if ch.CredentialsEncrypted != "" {
		plain, err := pkg.DecryptAES(ch.CredentialsEncrypted, uc.encryptionKey)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(plain), &existing); err != nil {
			return nil, err
		}
	}
	for k, v := range submitted {
		if v == "" {
			delete(existing, k)
		} else {
			existing[k] = v
		}
	}
	return existing, nil
}

// validateCredentialFields is the authoritative check behind ChannelUseCase's
// create/update paths (frontend validation is UX only): every submitted key
// must be declared by the kind's Metadata, every Required field must be
// present and non-empty, and each value must satisfy its field's
// Pattern/MinLen/MaxLen/Options (design doc Part II §11).
func validateCredentialFields(fields []channel.CredentialField, creds map[string]string) error {
	known := make(map[string]channel.CredentialField, len(fields))
	for _, f := range fields {
		known[f.Key] = f
	}
	for k, v := range creds {
		f, ok := known[k]
		if !ok {
			return ErrChannelCredentialInvalid
		}
		if f.MinLen > 0 && len(v) < f.MinLen {
			return ErrChannelCredentialInvalid
		}
		if f.MaxLen > 0 && len(v) > f.MaxLen {
			return ErrChannelCredentialInvalid
		}
		if f.Pattern != "" {
			matched, err := regexp.MatchString(f.Pattern, v)
			if err != nil || !matched {
				return ErrChannelCredentialInvalid
			}
		}
		if len(f.Options) > 0 && !containsString(f.Options, v) {
			return ErrChannelCredentialInvalid
		}
	}
	for _, f := range fields {
		if !f.Required {
			continue
		}
		if v, ok := creds[f.Key]; !ok || v == "" {
			return ErrChannelCredentialInvalid
		}
	}
	return nil
}

// validateCapabilitySubset enforces design doc Part II §11: submitted
// methods/regions/currencies/issuing-regions must each be a subset of the
// channel kind's MaxCapabilities, unless that kind's list is exactly ["*"].
func validateCapabilitySubset(max channel.Capabilities, methods, regions, currencies, issuing []string) error {
	maxMethods := make([]string, len(max.SupportedMethods))
	for i, m := range max.SupportedMethods {
		maxMethods[i] = string(m)
	}
	if !isSubsetOf(methods, maxMethods) {
		return ErrChannelCapabilityInvalid
	}
	if !isSubsetOf(regions, max.SupportedRegions) {
		return ErrChannelCapabilityInvalid
	}
	if !isSubsetOf(currencies, max.SupportedCurrencies) {
		return ErrChannelCapabilityInvalid
	}
	if !isSubsetOf(issuing, max.SupportedIssuingRegions) {
		return ErrChannelCapabilityInvalid
	}
	return nil
}

func isSubsetOf(sub, ceiling []string) bool {
	if containsString(ceiling, "*") {
		return true
	}
	for _, s := range sub {
		if !containsString(ceiling, s) {
			return false
		}
	}
	return true
}

func containsString(list []string, needle string) bool {
	for _, v := range list {
		if v == needle {
			return true
		}
	}
	return false
}

func decodeCapabilityFields(ch *model.PayChannel) (methods, regions, currencies, issuing []string) {
	_ = json.Unmarshal(ch.SupportedMethods, &methods)
	_ = json.Unmarshal(ch.SupportedRegions, &regions)
	_ = json.Unmarshal(ch.SupportedCurrencies, &currencies)
	_ = json.Unmarshal(ch.SupportedIssuingRegions, &issuing)
	return
}

func setCapabilityFields(ch *model.PayChannel, methods, regions, currencies, issuing []string) error {
	methodsJSON, err := json.Marshal(methods)
	if err != nil {
		return err
	}
	regionsJSON, err := json.Marshal(regions)
	if err != nil {
		return err
	}
	currenciesJSON, err := json.Marshal(currencies)
	if err != nil {
		return err
	}
	issuingJSON, err := json.Marshal(issuing)
	if err != nil {
		return err
	}
	ch.SupportedMethods = datatypes.JSON(methodsJSON)
	ch.SupportedRegions = datatypes.JSON(regionsJSON)
	ch.SupportedCurrencies = datatypes.JSON(currenciesJSON)
	ch.SupportedIssuingRegions = datatypes.JSON(issuingJSON)
	return nil
}

func weightOrDefault(w int) int {
	if w <= 0 {
		return 100
	}
	return w
}
