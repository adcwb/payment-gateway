package eventbus

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/adcwb/payment-gateway/internal/data/model"
)

func TestWebhookSink_DeliversSignedPayloadToEnabledEndpoints(t *testing.T) {
	db := newTestDB(t)
	const secret = "whsec_test"

	var gotBody []byte
	var gotSignature, gotEventType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		gotSignature = r.Header.Get("X-Payment-Gateway-Signature")
		gotEventType = r.Header.Get("X-Payment-Gateway-Event")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	db.Create(&model.PayMerchantWebhookEndpoint{
		ID: "ep_1", MerchantID: "mch_1", URL: srv.URL, Secret: secret, Enabled: true,
	})
	// A disabled endpoint must never receive a delivery attempt.
	disabledCalled := false
	disabledSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		disabledCalled = true
		w.WriteHeader(http.StatusOK)
	}))
	defer disabledSrv.Close()
	db.Create(&model.PayMerchantWebhookEndpoint{
		ID: "ep_2", MerchantID: "mch_1", URL: disabledSrv.URL, Secret: secret, Enabled: false,
	})

	sink := NewWebhookSink(db)
	payload := []byte(`{"id":"pi_1"}`)
	if err := sink.Deliver(context.Background(), "payment.captured", "mch_1", payload); err != nil {
		t.Fatalf("Deliver: %v", err)
	}

	if disabledCalled {
		t.Error("expected the disabled endpoint to never be called")
	}
	if string(gotBody) != string(payload) {
		t.Errorf("body = %q, want %q", gotBody, payload)
	}
	if gotEventType != "payment.captured" {
		t.Errorf("event type header = %q", gotEventType)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	wantSig := hex.EncodeToString(mac.Sum(nil))
	if gotSignature != wantSig {
		t.Errorf("signature = %q, want %q", gotSignature, wantSig)
	}
}

func TestWebhookSink_ReturnsErrorOnNon2xx(t *testing.T) {
	db := newTestDB(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	db.Create(&model.PayMerchantWebhookEndpoint{ID: "ep_1", MerchantID: "mch_1", URL: srv.URL, Secret: "s", Enabled: true})

	sink := NewWebhookSink(db)
	if err := sink.Deliver(context.Background(), "payment.captured", "mch_1", []byte(`{}`)); err == nil {
		t.Fatal("expected an error for a non-2xx response")
	}
}

func TestWebhookSink_NoEndpointsIsNotAnError(t *testing.T) {
	db := newTestDB(t)
	sink := NewWebhookSink(db)
	if err := sink.Deliver(context.Background(), "payment.captured", "mch_with_no_endpoints", []byte(`{}`)); err != nil {
		t.Fatalf("expected no error when a merchant has zero configured endpoints, got %v", err)
	}
}
