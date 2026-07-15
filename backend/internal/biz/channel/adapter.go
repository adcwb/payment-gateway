// Package channel defines the ChannelAdapter interface every payment channel
// (PSP, wallet, crypto processor) implements, plus the capability model the
// routing engine filters candidates by. This package is dependency-free with
// respect to internal/biz — it never imports it — mirroring the style of
// ai-gateway's internal/biz/guardrail and internal/biz/vectorindex packages.
package channel

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"gorm.io/datatypes"
)

// MethodType identifies a payment method family. wallet-token methods (Apple
// Pay/Google Pay) are NOT separate acquiring rails — they still settle over a
// card network — so they share MethodCard's channel capability by convention;
// an adapter that accepts card tokens transparently accepts wallet tokens too.
type MethodType string

const (
	MethodCard      MethodType = "card"
	MethodApplePay  MethodType = "apple_pay"
	MethodGooglePay MethodType = "google_pay"
	MethodAlipay    MethodType = "alipay"
	MethodWeChatPay MethodType = "wechat_pay"
	MethodPayPal    MethodType = "paypal"
	MethodCrypto    MethodType = "crypto"
)

// Money is always minor units (cents) of an ISO 4217 currency.
type Money struct {
	Currency    string
	AmountMinor int64
}

// Capabilities is the set of static declarations a configured channel makes
// about what it can process. The routing engine filters candidates against
// this before ever invoking the adapter — an adapter method is never called
// for a (method, region, currency, cross-border) combination it didn't declare.
type Capabilities struct {
	SupportedMethods        []MethodType
	SupportedRegions        []string // ISO country codes, or "*" for any
	SupportedCurrencies     []string // ISO 4217, or "*" for any
	SupportsCrossBorder     bool
	SupportedIssuingRegions []string // card issuing countries this channel can settle; empty = same as SupportedRegions
}

func (c Capabilities) SupportsMethod(m MethodType) bool {
	for _, x := range c.SupportedMethods {
		if x == m {
			return true
		}
	}
	return false
}

func (c Capabilities) SupportsRegion(region string) bool {
	return containsOrWildcard(c.SupportedRegions, region)
}

func (c Capabilities) SupportsCurrency(currency string) bool {
	return containsOrWildcard(c.SupportedCurrencies, currency)
}

func (c Capabilities) SupportsIssuingRegion(country string) bool {
	if len(c.SupportedIssuingRegions) == 0 {
		return c.SupportsRegion(country)
	}
	return containsOrWildcard(c.SupportedIssuingRegions, country)
}

func containsOrWildcard(list []string, needle string) bool {
	for _, v := range list {
		if v == "*" || v == needle {
			return true
		}
	}
	return false
}

// CapabilitiesFromJSON decodes the raw JSON capability columns stored on a
// configured channel account into a Capabilities value. It takes raw
// datatypes.JSON rather than a model type so this package stays
// dependency-free with respect to internal/data/model (this file's own
// package doc). Shared by ChannelUseCase (routing-time capability reads) and
// RoutingUseCase (chain validation at rule create/update) so both read a
// channel's account-level capabilities the same way.
func CapabilitiesFromJSON(methods, regions, currencies, issuingRegions datatypes.JSON, supportsCrossBorder bool) Capabilities {
	var m, r, c, iss []string
	_ = json.Unmarshal(methods, &m)
	_ = json.Unmarshal(regions, &r)
	_ = json.Unmarshal(currencies, &c)
	_ = json.Unmarshal(issuingRegions, &iss)
	caps := Capabilities{
		SupportedRegions:        r,
		SupportedCurrencies:     c,
		SupportsCrossBorder:     supportsCrossBorder,
		SupportedIssuingRegions: iss,
	}
	for _, x := range m {
		caps.SupportedMethods = append(caps.SupportedMethods, MethodType(x))
	}
	return caps
}

// Config is what an adapter needs to talk to one configured channel instance.
type Config struct {
	SandboxMode bool
	Credentials map[string]string // decrypted; never logged, never persisted by the adapter itself
}

type AuthorizeRequest struct {
	IdempotencyKey     string
	Amount             Money
	MethodType         MethodType
	PaymentMethodToken string // opaque token from the channel's own client-side SDK — never a raw PAN
	ReturnURL          string
	Metadata           map[string]string
}

// Status strings shared across Authorize/Capture/Refund/QueryStatus results —
// deliberately a small closed set the biz layer's state machine switches on.
const (
	StatusAuthorized = "authorized"
	StatusPending    = "pending" // e.g. awaiting 3DS challenge, wallet redirect, or crypto confirmation
	StatusCaptured   = "captured"
	StatusFailed     = "failed"
	StatusCanceled   = "canceled"
	StatusSucceeded  = "succeeded" // refunds
)

type AuthorizeResult struct {
	ChannelReference   string
	Status             string
	ClientSecret       string // for client-side confirmation (e.g. Stripe PaymentIntent client_secret)
	CardNetwork        string
	CardIssuingCountry string
	FailureReason      string
}

type CaptureRequest struct {
	ChannelReference string
	Amount           Money // <= authorized amount; partial capture
}

type CaptureResult struct {
	Status           string
	SettlementAmount Money  // what the channel reports it will settle to the merchant
	SettlementFxRate string // channel-reported rate snapshot, informational only
	FailureReason    string
}

type VoidRequest struct {
	ChannelReference string
	Reason           string
}

type VoidResult struct {
	Status        string
	FailureReason string
}

type RefundRequest struct {
	ChannelReference string
	Amount           Money
	IdempotencyKey   string
	Reason           string
}

type RefundResult struct {
	ChannelReference string
	Status           string
	FailureReason    string
}

type StatusResult struct {
	Status           string
	SettlementAmount Money
	FailureReason    string
}

// WebhookEvent is the normalized shape every adapter's ParseWebhookEvent
// produces from its channel-specific payload, so biz/webhook.go never needs
// to know each channel's raw wire format. EventID/OccurredAt are the
// provider's own event identity — added to the contract now, while every
// adapter lives in this repo, so a future inbound event store (dedup/replay)
// never has to retrofit external adapters (design doc Part I §5).
type WebhookEvent struct {
	EventID          string    // provider's own event id (e.g. Stripe evt_...); "" if the provider has none
	OccurredAt       time.Time // provider-reported event time; zero if unknown
	Type             string    // "payment.authorized" | "payment.captured" | "payment.failed" | "refund.succeeded" | "refund.failed"
	ChannelReference string
	Status           string
	SettlementAmount Money
	FailureReason    string
}

// FieldType is the input shape the console renders a CredentialField as.
type FieldType string

const (
	FieldTypeText     FieldType = "text"
	FieldTypePassword FieldType = "password"
	FieldTypeTextarea FieldType = "textarea"
	FieldTypeSelect   FieldType = "select"
	FieldTypeNumber   FieldType = "number"
	FieldTypeURL      FieldType = "url"
)

// CredentialField declares one key an adapter reads from Config.Credentials.
// Field names are sourced from each provider's own API docs (see per-adapter
// Metadata()) so the console's create/edit form and the server-side
// validation in ChannelUseCase are both driven by the same declaration.
type CredentialField struct {
	Key         string
	Label       string // English fallback only — console i18n overrides by (kind, key)
	Type        FieldType
	Placeholder string
	Example     string
	Description string
	Group       string // semantic grouping key (e.g. "certificate"); layout is the frontend's decision
	Secret      bool   // masked input, never echoed back
	Required    bool
	Pattern     string // conservative regex (prefix assertions, not exact lengths); "" = none
	MinLen      int
	MaxLen      int
	Options     []string // for Type == FieldTypeSelect
}

// Metadata is a channel kind's static, side-effect-free self-description —
// what the console needs to render a create/edit form and what
// ChannelUseCase needs to validate one, without either hand-coding
// per-provider knowledge that belongs to the adapter.
type Metadata struct {
	DisplayName      string
	IconKey          string // stable key the console maps to a locally-bundled icon; never a URL or binary
	DocsURL          string
	CredentialFields []CredentialField
	// MaxCapabilities is the provider-level ceiling — the maximum
	// method/region/currency/cross-border envelope this kind can ever
	// support. It is the denominator ChannelUseCase validates a configured
	// account's own (narrower) capabilities against, and the seed the
	// console's create form defaults to. It is distinct from a configured
	// PayChannel's own account-level capabilities (design doc Part II §8).
	MaxCapabilities Capabilities
}

// Descriptor is the static, side-effect-free description of a channel kind —
// what ListChannelKinds and channel validation need. Separated from
// Operations (interface composition, not a second registry) so the parts of
// the system that only need to describe a kind never depend on the parts
// that call out to it.
type Descriptor interface {
	Kind() string
	Metadata() Metadata
}

// Operations are the runtime payment calls against one configured account.
// They return outcomes; per design doc Architecture Principle 3, an adapter
// never reads or writes PaymentIntent state — the biz layer decides what an
// outcome means for the intent's lifecycle.
type Operations interface {
	Authorize(ctx context.Context, cfg Config, req AuthorizeRequest) (*AuthorizeResult, error)
	Capture(ctx context.Context, cfg Config, req CaptureRequest) (*CaptureResult, error)
	Void(ctx context.Context, cfg Config, req VoidRequest) (*VoidResult, error)
	Refund(ctx context.Context, cfg Config, req RefundRequest) (*RefundResult, error)
	QueryStatus(ctx context.Context, cfg Config, channelReference string) (*StatusResult, error)

	VerifyWebhook(cfg Config, r *http.Request, body []byte) error
	ParseWebhookEvent(body []byte) (*WebhookEvent, error)
}

// Adapter is implemented by every payment channel kind.
type Adapter interface {
	Descriptor
	Operations
}

// CredentialVerifier is an optional interface an Adapter may additionally
// implement to perform a live "test connection" call against the configured
// account. Discovered by type assertion so it never fattens the required
// Adapter interface — only a kind with a real API to call against can
// implement it truthfully (deferred: no kind in this repo implements it yet).
type CredentialVerifier interface {
	VerifyCredentials(ctx context.Context, cfg Config) error
}

// Registry maps a channel kind string (model.ChannelKindStripe, etc.) to its
// Adapter implementation. Adding a new channel kind never touches routing
// code — see CONTRIBUTING.md.
type Registry struct {
	adapters map[string]Adapter
}

func NewRegistry() *Registry {
	return &Registry{adapters: make(map[string]Adapter)}
}

func (r *Registry) Register(kind string, a Adapter) {
	r.adapters[kind] = a
}

func (r *Registry) Get(kind string) (Adapter, bool) {
	a, ok := r.adapters[kind]
	return a, ok
}

// Metadata returns the registered kind's static description.
func (r *Registry) Metadata(kind string) (Metadata, bool) {
	a, ok := r.adapters[kind]
	if !ok {
		return Metadata{}, false
	}
	return a.Metadata(), true
}

// Kinds returns every registered kind string, sorted, for a stable
// ListChannelKinds response.
func (r *Registry) Kinds() []string {
	kinds := make([]string, 0, len(r.adapters))
	for k := range r.adapters {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	return kinds
}
