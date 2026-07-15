package channel

import "testing"

func TestCapabilities_SupportsMethod(t *testing.T) {
	caps := Capabilities{SupportedMethods: []MethodType{MethodCard, MethodApplePay}}
	if !caps.SupportsMethod(MethodCard) {
		t.Error("expected MethodCard to be supported")
	}
	if caps.SupportsMethod(MethodAlipay) {
		t.Error("expected MethodAlipay to be unsupported")
	}
}

func TestCapabilities_SupportsRegion(t *testing.T) {
	cases := []struct {
		name    string
		regions []string
		region  string
		want    bool
	}{
		{"exact match", []string{"US", "CA"}, "US", true},
		{"no match", []string{"US", "CA"}, "DE", false},
		{"wildcard", []string{"*"}, "DE", true},
		{"empty list", nil, "US", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			caps := Capabilities{SupportedRegions: c.regions}
			if got := caps.SupportsRegion(c.region); got != c.want {
				t.Errorf("SupportsRegion(%q) = %v, want %v", c.region, got, c.want)
			}
		})
	}
}

func TestCapabilities_SupportsCurrency(t *testing.T) {
	caps := Capabilities{SupportedCurrencies: []string{"USD", "EUR"}}
	if !caps.SupportsCurrency("USD") {
		t.Error("expected USD to be supported")
	}
	if caps.SupportsCurrency("JPY") {
		t.Error("expected JPY to be unsupported")
	}
}

func TestCapabilities_SupportsIssuingRegion(t *testing.T) {
	// Empty SupportedIssuingRegions falls back to SupportedRegions.
	caps := Capabilities{SupportedRegions: []string{"US"}}
	if !caps.SupportsIssuingRegion("US") {
		t.Error("expected fallback to SupportedRegions to accept US")
	}
	if caps.SupportsIssuingRegion("DE") {
		t.Error("expected fallback to SupportedRegions to reject DE")
	}

	// An explicit SupportedIssuingRegions list overrides the fallback.
	caps2 := Capabilities{SupportedRegions: []string{"US"}, SupportedIssuingRegions: []string{"*"}}
	if !caps2.SupportsIssuingRegion("DE") {
		t.Error("expected explicit wildcard issuing regions to accept DE")
	}
}

func TestRegistry_RegisterAndGet(t *testing.T) {
	r := NewRegistry()
	if _, ok := r.Get("stripe"); ok {
		t.Fatal("expected empty registry to have no 'stripe' entry")
	}
	adapter := NewMockAdapter("stripe", Capabilities{})
	r.Register("stripe", adapter)
	got, ok := r.Get("stripe")
	if !ok {
		t.Fatal("expected registered adapter to be found")
	}
	if got.Kind() != "stripe" {
		t.Errorf("Kind() = %q, want %q", got.Kind(), "stripe")
	}
}
