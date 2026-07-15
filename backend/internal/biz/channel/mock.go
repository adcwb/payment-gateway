package channel

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
)

// MockAdapter is the stub shape expected of a not-yet-integrated channel
// (docs/design/01-channel-adapters-and-routing.md P0 scope decision):
// Alipay, WeChat Pay, PayPal, UnionPay, a cross-border specialist (Airwallex/
// LianLian/PingPong-shaped), and a crypto processor (BitPay/Coinbase
// Commerce-shaped) all need a real merchant account/sandbox credentials this
// environment doesn't have. Each mock implements the full ChannelAdapter
// contract and behaves deterministically (always succeeds) so the routing
// engine, ledger, and lifecycle state machine can be exercised end-to-end in
// tests and local dev before a real credential is ever plugged in — swap the
// registry entry for a real adapter without touching any caller.
type MockAdapter struct {
	kind string
	meta Metadata
}

func NewMockAdapter(kind string, caps Capabilities) *MockAdapter {
	return &MockAdapter{kind: kind, meta: Metadata{DisplayName: kind, MaxCapabilities: caps}}
}

// NewMockAdapterWithMetadata is used by the per-kind constructors below,
// which need a full Metadata (credential fields, display name) rather than
// just a bare capability set.
func NewMockAdapterWithMetadata(kind string, meta Metadata) *MockAdapter {
	return &MockAdapter{kind: kind, meta: meta}
}

func (m *MockAdapter) Kind() string       { return m.kind }
func (m *MockAdapter) Metadata() Metadata { return m.meta }

func mockReference(kind string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("mock_%s_%s", kind, hex.EncodeToString(b))
}

func (m *MockAdapter) Authorize(ctx context.Context, cfg Config, req AuthorizeRequest) (*AuthorizeResult, error) {
	return &AuthorizeResult{
		ChannelReference: mockReference(m.kind),
		Status:           StatusAuthorized,
	}, nil
}

func (m *MockAdapter) Capture(ctx context.Context, cfg Config, req CaptureRequest) (*CaptureResult, error) {
	return &CaptureResult{
		Status:           StatusCaptured,
		SettlementAmount: req.Amount,
	}, nil
}

func (m *MockAdapter) Void(ctx context.Context, cfg Config, req VoidRequest) (*VoidResult, error) {
	return &VoidResult{Status: StatusCanceled}, nil
}

func (m *MockAdapter) Refund(ctx context.Context, cfg Config, req RefundRequest) (*RefundResult, error) {
	return &RefundResult{
		ChannelReference: mockReference(m.kind + "_refund"),
		Status:           StatusSucceeded,
	}, nil
}

func (m *MockAdapter) QueryStatus(ctx context.Context, cfg Config, channelReference string) (*StatusResult, error) {
	return &StatusResult{Status: StatusCaptured}, nil
}

// VerifyWebhook stays permissive when the channel has no webhook_secret
// configured (matches every mock's original "accept anything" behavior). When
// a webhook_secret IS configured, it requires a valid HMAC-SHA256(body,
// webhook_secret) signature in the X-Mock-Signature header — this is what
// makes the mocks exercise the credential schema end-to-end rather than being
// a permanent verification no-op (gap-analysis TODO, closed by design doc
// Part II §17).
func (m *MockAdapter) VerifyWebhook(cfg Config, r *http.Request, body []byte) error {
	secret := cfg.Credentials["webhook_secret"]
	if secret == "" {
		return nil
	}
	sig := r.Header.Get("X-Mock-Signature")
	if sig == "" {
		return fmt.Errorf("mock(%s): missing X-Mock-Signature header", m.kind)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(sig), []byte(expected)) != 1 {
		return fmt.Errorf("mock(%s): signature mismatch", m.kind)
	}
	return nil
}

type mockWebhookPayload struct {
	EventID          string `json:"eventId"`
	Type             string `json:"type"`
	ChannelReference string `json:"channelReference"`
	Status           string `json:"status"`
}

func (m *MockAdapter) ParseWebhookEvent(body []byte) (*WebhookEvent, error) {
	var p mockWebhookPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("mock(%s): decode webhook payload: %w", m.kind, err)
	}
	return &WebhookEvent{EventID: p.EventID, Type: p.Type, ChannelReference: p.ChannelReference, Status: p.Status}, nil
}

// mockWebhookSecretField is appended to every mock kind's credential fields —
// optional, so existing unconfigured mocks keep behaving exactly as before
// (VerifyWebhook stays a no-op until an operator opts in).
var mockWebhookSecretField = CredentialField{
	Key:         "webhook_secret",
	Label:       "Webhook signing secret",
	Type:        FieldTypePassword,
	Description: "Optional. When set, inbound webhooks must carry a valid HMAC-SHA256 signature computed with this secret.",
}

// NewAlipayMockAdapter, NewWeChatPayMockAdapter, etc. pre-populate the
// capability bits and credential field shape a real integration would
// declare (field names sourced from each provider's own API docs), so the
// routing engine and the console's create/edit form both behave realistically
// against these stubs.
func NewAlipayMockAdapter() *MockAdapter {
	return NewMockAdapterWithMetadata("alipay", Metadata{
		DisplayName: "Alipay",
		IconKey:     "alipay",
		DocsURL:     "https://opendocs.alipay.com/open/",
		CredentialFields: []CredentialField{
			{Key: "app_id", Label: "App ID", Type: FieldTypeText, Required: true, Example: "2021000000000000"},
			{Key: "private_key", Label: "Merchant Private Key (RSA2)", Type: FieldTypeTextarea, Secret: true, Required: true, Description: "PEM-encoded RSA2 private key."},
			{Key: "alipay_public_key", Label: "Alipay Public Key", Type: FieldTypeTextarea, Required: true, Description: "PEM-encoded public key issued by Alipay."},
			mockWebhookSecretField,
		},
		MaxCapabilities: Capabilities{
			SupportedMethods:    []MethodType{MethodAlipay},
			SupportedRegions:    []string{"CN", "HK", "MO", "SG"},
			SupportedCurrencies: []string{"CNY", "USD", "HKD", "SGD"},
			SupportsCrossBorder: false,
		},
	})
}

func NewWeChatPayMockAdapter() *MockAdapter {
	return NewMockAdapterWithMetadata("wechat_pay", Metadata{
		DisplayName: "WeChat Pay",
		IconKey:     "wechat_pay",
		DocsURL:     "https://pay.weixin.qq.com/docs/merchant/",
		CredentialFields: []CredentialField{
			{Key: "appid", Label: "App ID", Type: FieldTypeText, Required: true},
			{Key: "mchid", Label: "Merchant ID", Type: FieldTypeText, Required: true},
			{Key: "api_v3_key", Label: "APIv3 Key", Type: FieldTypePassword, Secret: true, Required: true},
			{Key: "cert_serial_no", Label: "Certificate Serial No.", Type: FieldTypeText, Required: true, Group: "certificate"},
			{Key: "private_key", Label: "Merchant Private Key", Type: FieldTypeTextarea, Secret: true, Required: true, Group: "certificate", Description: "PEM-encoded private key matching the certificate serial number above."},
			mockWebhookSecretField,
		},
		MaxCapabilities: Capabilities{
			SupportedMethods:    []MethodType{MethodWeChatPay},
			SupportedRegions:    []string{"CN", "HK", "MO"},
			SupportedCurrencies: []string{"CNY", "HKD"},
			SupportsCrossBorder: false,
		},
	})
}

func NewPayPalMockAdapter() *MockAdapter {
	return NewMockAdapterWithMetadata("paypal", Metadata{
		DisplayName: "PayPal",
		IconKey:     "paypal",
		DocsURL:     "https://developer.paypal.com/docs/api/overview/",
		CredentialFields: []CredentialField{
			{Key: "client_id", Label: "Client ID", Type: FieldTypeText, Required: true},
			{Key: "client_secret", Label: "Client Secret", Type: FieldTypePassword, Secret: true, Required: true},
			mockWebhookSecretField,
		},
		MaxCapabilities: Capabilities{
			SupportedMethods:    []MethodType{MethodPayPal},
			SupportedRegions:    []string{"*"},
			SupportedCurrencies: []string{"USD", "EUR", "GBP", "AUD", "CAD"},
			SupportsCrossBorder: true,
		},
	})
}

func NewUnionPayMockAdapter() *MockAdapter {
	return NewMockAdapterWithMetadata("unionpay", Metadata{
		DisplayName: "UnionPay",
		IconKey:     "unionpay",
		CredentialFields: []CredentialField{
			{Key: "mer_id", Label: "Merchant ID", Type: FieldTypeText, Required: true},
			{Key: "sign_cert", Label: "Signing Certificate", Type: FieldTypeTextarea, Secret: true, Required: true, Group: "certificate", Description: "PEM-encoded signing certificate."},
			mockWebhookSecretField,
		},
		MaxCapabilities: Capabilities{
			SupportedMethods:    []MethodType{MethodCard},
			SupportedRegions:    []string{"CN"},
			SupportedCurrencies: []string{"CNY"},
			SupportsCrossBorder: false,
		},
	})
}

// NewCrossBorderSpecialistMockAdapter models an Airwallex/LianLian/PingPong-
// shaped acquirer: already holds the cross-border settlement/FX licenses, so
// the routing engine should prefer it whenever is_cross_border is true and a
// merchant-scoped rule doesn't say otherwise (docs/design/07).
func NewCrossBorderSpecialistMockAdapter() *MockAdapter {
	return NewMockAdapterWithMetadata("cross_border_specialist", Metadata{
		DisplayName: "Cross-border specialist",
		IconKey:     "cross_border",
		CredentialFields: []CredentialField{
			{Key: "api_key", Label: "API Key", Type: FieldTypePassword, Secret: true, Required: true},
			{Key: "account_id", Label: "Account ID", Type: FieldTypeText, Required: true},
			mockWebhookSecretField,
		},
		MaxCapabilities: Capabilities{
			SupportedMethods:        []MethodType{MethodCard},
			SupportedRegions:        []string{"*"},
			SupportedCurrencies:     []string{"*"},
			SupportsCrossBorder:     true,
			SupportedIssuingRegions: []string{"*"},
		},
	})
}

// NewCryptoProcessorMockAdapter models a BitPay/Coinbase Commerce-shaped
// processor: gateway never holds a private key, the processor handles chain
// monitoring and fiat settlement (docs/design's crypto = processor decision).
func NewCryptoProcessorMockAdapter() *MockAdapter {
	return NewMockAdapterWithMetadata("crypto_processor", Metadata{
		DisplayName: "Crypto processor",
		IconKey:     "crypto",
		CredentialFields: []CredentialField{
			{Key: "api_key", Label: "API Key", Type: FieldTypePassword, Secret: true, Required: true},
			mockWebhookSecretField,
		},
		MaxCapabilities: Capabilities{
			SupportedMethods:    []MethodType{MethodCrypto},
			SupportedRegions:    []string{"*"},
			SupportedCurrencies: []string{"BTC", "ETH", "USDT", "USDC"},
			SupportsCrossBorder: true,
		},
	})
}
