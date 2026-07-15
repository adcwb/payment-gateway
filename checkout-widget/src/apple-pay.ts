// Apple Pay is a tokenized wallet over the existing card rails, not a
// separate acquiring network (docs/design/06-wallet-tokens-apple-google-pay.md)
// — when the merchant's channel is Stripe (the one fully-wired channel in
// this version), Stripe.js's own Payment Request Button performs the whole
// `ApplePaySession` merchant-validation handshake against Stripe's servers
// internally; nothing here needs to proxy that handshake itself. What this
// gateway *does* own is serving the domain verification file Apple requires
// before any of that will work (`GET /.well-known/apple-developer-
// merchantid-domain-association`, backend/internal/service/webhook.go) and
// registering the domain with the channel (Stripe's `ApplePayDomain` API) —
// the latter is not yet automated (P1 follow-up), so an operator must
// register the checkout's domain with Stripe manually until then.

declare global {
  interface Window {
    ApplePaySession?: {
      canMakePayments(): boolean;
      new (version: number, request: unknown): unknown;
    };
  }
}

/** Device/browser-level availability check — Safari on an Apple device only. */
export function isApplePayAvailable(): boolean {
  return typeof window !== "undefined" && !!window.ApplePaySession && window.ApplePaySession.canMakePayments();
}
