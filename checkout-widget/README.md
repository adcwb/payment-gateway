# @payment-gateway/checkout-widget

Embeddable, framework-agnostic checkout snippet for merchants integrating with a
self-hosted [payment-gateway](../README.md) instance. See
[docs/design/09-web-console-and-checkout-widget.md](../docs/design/09-web-console-and-checkout-widget.md).

## What it does

1. Calls `GET /v1/checkout/methods` to find which payment methods are eligible for the
   customer's region and the merchant's configured channels.
2. Narrows Apple Pay / Google Pay further with an on-device capability check
   (`ApplePaySession.canMakePayments()` / Google Pay's `isReadyToPay`) so a method the
   server allows but this browser can't actually present never renders a dead button.
3. Renders one button per eligible method and hands control back to the host page via
   `onMethodSelected` — this widget never collects card data itself. Card/wallet token
   collection is the underlying channel's own client-side SDK's job (e.g. Stripe
   Elements or Stripe's Payment Request Button), keeping a correctly-configured
   deployment at PCI SAQ-A.

## Usage

```html
<script src="https://your-gateway.example.com/checkout-widget/checkout-widget.js"></script>
<div id="checkout"></div>
<script>
  const checkout = new PaymentGatewayCheckout({
    apiBase: "https://your-gateway.example.com",
    storeId: "str_...",
    onMethodSelected: (method) => {
      // Hand off to the channel's SDK (e.g. Stripe Elements) for `method`,
      // then POST the resulting token to /v1/payment-intents/{id}/confirm.
    },
  });
  checkout.mount(document.getElementById("checkout"));
</script>
```

## Known gap

`GET /v1/checkout/methods` currently authenticates with the same merchant secret key
(`sk-pay-*`) as every other `PaymentService` call — that key must never be embedded in
browser-shipped code. Until payment-gateway ships a publishable-key scheme (tracked as a
P1 follow-up), proxy this call through your own backend rather than setting
`authToken` directly in a client bundle.

## Build

```bash
npm install
npm run build   # -> dist/checkout-widget.js (UMD) + dist/checkout-widget.mjs (ESM)
```
