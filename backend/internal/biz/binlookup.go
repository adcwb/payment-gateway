package biz

import "strings"

// binRangeCountry is a small, deliberately incomplete reference table of BIN
// (card issuer identification number) prefixes to issuing country, used only
// as a fallback (docs/design/07-cross-border-payments-and-fx.md) when the
// channel itself doesn't return card metadata (Stripe, for example, always
// does via ChargePaymentMethodDetailsCard.Country — this table exists for
// channels that don't). It is intentionally not a complete BIN database:
// operators who need authoritative BIN data should plug in a real BIN lookup
// provider behind this same function.
var binRangeCountry = map[string]string{
	"4":      "US", // Visa (very coarse fallback — most channels supply the real country)
	"51":     "US", // Mastercard
	"52":     "US",
	"53":     "US",
	"54":     "US",
	"55":     "US",
	"34":     "US", // Amex
	"37":     "US",
	"62":     "CN", // UnionPay
}

// LookupCardIssuingCountry returns a best-effort issuing country for a card
// BIN (first 6-8 digits), longest-prefix-match first. Returns ("", false) when
// nothing matches — callers should treat that as "unknown", not "domestic".
func LookupCardIssuingCountry(bin string) (string, bool) {
	bin = strings.TrimSpace(bin)
	for length := len(bin); length > 0; length-- {
		if length > 8 {
			continue
		}
		if country, ok := binRangeCountry[bin[:length]]; ok {
			return country, true
		}
	}
	return "", false
}

// IsCrossBorder reports whether a transaction crosses a border for routing/
// compliance purposes: the card's issuing country differs from the merchant's
// country of registration. An unknown issuing country is treated as NOT
// cross-border (conservative default — routes to the cheaper domestic chain
// rather than assuming the more expensive cross-border path) but is logged by
// callers so operators can tighten the fallback table over time.
func IsCrossBorder(cardIssuingCountry, merchantCountry string) bool {
	if cardIssuingCountry == "" || merchantCountry == "" {
		return false
	}
	return !strings.EqualFold(cardIssuingCountry, merchantCountry)
}
