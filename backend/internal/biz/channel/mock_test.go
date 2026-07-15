package channel

import (
	"context"
	"strings"
	"testing"
)

func TestMockAdapter_AuthorizeCaptureRefundLifecycle(t *testing.T) {
	ctx := context.Background()
	cfg := Config{}
	adapter := NewMockAdapter("test_kind", Capabilities{SupportedMethods: []MethodType{MethodCard}})

	authRes, err := adapter.Authorize(ctx, cfg, AuthorizeRequest{Amount: Money{Currency: "USD", AmountMinor: 1000}})
	if err != nil {
		t.Fatalf("Authorize: %v", err)
	}
	if authRes.Status != StatusAuthorized {
		t.Errorf("Authorize status = %q, want %q", authRes.Status, StatusAuthorized)
	}
	if !strings.HasPrefix(authRes.ChannelReference, "mock_test_kind_") {
		t.Errorf("ChannelReference = %q, want mock_test_kind_ prefix", authRes.ChannelReference)
	}

	capRes, err := adapter.Capture(ctx, cfg, CaptureRequest{ChannelReference: authRes.ChannelReference, Amount: Money{Currency: "USD", AmountMinor: 1000}})
	if err != nil {
		t.Fatalf("Capture: %v", err)
	}
	if capRes.Status != StatusCaptured {
		t.Errorf("Capture status = %q, want %q", capRes.Status, StatusCaptured)
	}
	if capRes.SettlementAmount.AmountMinor != 1000 {
		t.Errorf("SettlementAmount = %+v, want AmountMinor=1000", capRes.SettlementAmount)
	}

	refRes, err := adapter.Refund(ctx, cfg, RefundRequest{ChannelReference: authRes.ChannelReference, Amount: Money{Currency: "USD", AmountMinor: 500}})
	if err != nil {
		t.Fatalf("Refund: %v", err)
	}
	if refRes.Status != StatusSucceeded {
		t.Errorf("Refund status = %q, want %q", refRes.Status, StatusSucceeded)
	}

	statusRes, err := adapter.QueryStatus(ctx, cfg, authRes.ChannelReference)
	if err != nil {
		t.Fatalf("QueryStatus: %v", err)
	}
	if statusRes.Status != StatusCaptured {
		t.Errorf("QueryStatus status = %q, want %q", statusRes.Status, StatusCaptured)
	}
}

func TestMockAdapter_ParseWebhookEvent(t *testing.T) {
	adapter := NewMockAdapter("test_kind", Capabilities{})
	body := []byte(`{"type":"payment.captured","channelReference":"mock_test_kind_abc123","status":"captured"}`)
	evt, err := adapter.ParseWebhookEvent(body)
	if err != nil {
		t.Fatalf("ParseWebhookEvent: %v", err)
	}
	if evt.Type != "payment.captured" || evt.ChannelReference != "mock_test_kind_abc123" || evt.Status != "captured" {
		t.Errorf("unexpected parsed event: %+v", evt)
	}
}

func TestMockAdapter_ParseWebhookEvent_InvalidJSON(t *testing.T) {
	adapter := NewMockAdapter("test_kind", Capabilities{})
	if _, err := adapter.ParseWebhookEvent([]byte("not json")); err == nil {
		t.Fatal("expected an error for invalid JSON payload")
	}
}

func TestMockAdapter_VerifyWebhook_AlwaysNil(t *testing.T) {
	adapter := NewMockAdapter("test_kind", Capabilities{})
	if err := adapter.VerifyWebhook(Config{}, nil, nil); err != nil {
		t.Errorf("expected mock VerifyWebhook to always succeed, got %v", err)
	}
}

func TestChannelKindConstructors_DeclareExpectedCapabilities(t *testing.T) {
	cases := []struct {
		name    string
		adapter Adapter
		method  MethodType
	}{
		{"alipay", NewAlipayMockAdapter(), MethodAlipay},
		{"wechat_pay", NewWeChatPayMockAdapter(), MethodWeChatPay},
		{"paypal", NewPayPalMockAdapter(), MethodPayPal},
		{"unionpay", NewUnionPayMockAdapter(), MethodCard},
		{"cross_border_specialist", NewCrossBorderSpecialistMockAdapter(), MethodCard},
		{"crypto_processor", NewCryptoProcessorMockAdapter(), MethodCrypto},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			caps := c.adapter.Metadata().MaxCapabilities
			if !caps.SupportsMethod(c.method) {
				t.Errorf("%s: expected capability %q, got %+v", c.name, c.method, caps.SupportedMethods)
			}
		})
	}
	if !NewCrossBorderSpecialistMockAdapter().Metadata().MaxCapabilities.SupportsCrossBorder {
		t.Error("expected cross_border_specialist to declare SupportsCrossBorder=true")
	}
	if NewUnionPayMockAdapter().Metadata().MaxCapabilities.SupportsCrossBorder {
		t.Error("expected unionpay (domestic-only) to declare SupportsCrossBorder=false")
	}
}
