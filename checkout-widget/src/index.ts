import { isApplePayAvailable } from "./apple-pay";
import { isGooglePayAvailable } from "./google-pay";
import type { CheckoutOptions, EligibleMethod, MethodType } from "./types";

export type { CheckoutOptions, EligibleMethod, MethodType };

const METHOD_LABELS: Record<MethodType, string> = {
  METHOD_TYPE_CARD: "Card",
  METHOD_TYPE_APPLE_PAY: "Apple Pay",
  METHOD_TYPE_GOOGLE_PAY: "Google Pay",
  METHOD_TYPE_ALIPAY: "Alipay",
  METHOD_TYPE_WECHAT_PAY: "WeChat Pay",
  METHOD_TYPE_PAYPAL: "PayPal",
  METHOD_TYPE_CRYPTO: "Crypto",
};

/**
 * PaymentGatewayCheckout renders the set of payment methods eligible for one
 * checkout: it asks the gateway which methods the merchant's region/channel
 * configuration allows (docs/design/01-channel-adapters-and-routing.md), then
 * narrows Apple Pay / Google Pay further by an on-device feature probe
 * (docs/design/06-wallet-tokens-apple-google-pay.md) before rendering a
 * button — a method the server allows but this browser/device can't actually
 * present (e.g. Apple Pay outside Safari) never renders a dead button.
 *
 * This widget does NOT collect card data itself — once a method is picked,
 * the caller is expected to hand off to that channel's own client-side SDK
 * (Stripe Elements / Stripe's Payment Request Button for card+wallets) to
 * produce a payment method token, then call
 * `POST /v1/payment-intents/{id}/confirm` with that token. Keeping raw PAN
 * entry out of this widget entirely is what keeps a deployment at PCI SAQ-A
 * (docs/design/04-security-and-pci-scope.md).
 */
export class PaymentGatewayCheckout {
  constructor(private opts: CheckoutOptions) {}

  /** Fetches server-eligible methods, then narrows Apple/Google Pay by device capability. */
  async eligibleMethods(): Promise<EligibleMethod[]> {
    const params = new URLSearchParams({ storeId: this.opts.storeId });
    if (this.opts.region) params.set("region", this.opts.region);

    const headers: Record<string, string> = {};
    if (this.opts.authToken) headers["Authorization"] = `Bearer ${this.opts.authToken}`;

    const res = await fetch(`${this.opts.apiBase}/v1/checkout/methods?${params.toString()}`, { headers });
    if (!res.ok) {
      throw new Error(`payment-gateway: failed to fetch eligible methods (HTTP ${res.status})`);
    }
    const body = (await res.json()) as { methods?: EligibleMethod[] };
    const serverMethods = body.methods ?? [];

    const [applePayOk, googlePayOk] = await Promise.all([
      Promise.resolve(isApplePayAvailable()),
      isGooglePayAvailable(),
    ]);

    return serverMethods.filter((m) => {
      if (m.methodType === "METHOD_TYPE_APPLE_PAY") return applePayOk;
      if (m.methodType === "METHOD_TYPE_GOOGLE_PAY") return googlePayOk;
      return true;
    });
  }

  /** Renders one button per eligible method into `container`. */
  async mount(container: HTMLElement): Promise<void> {
    container.innerHTML = "";
    let methods: EligibleMethod[];
    try {
      methods = await this.eligibleMethods();
    } catch (err) {
      container.textContent = err instanceof Error ? err.message : String(err);
      return;
    }
    if (methods.length === 0) {
      container.textContent = "No payment methods are available for this region.";
      return;
    }
    for (const m of methods) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "pgw-checkout-method";
      btn.textContent = METHOD_LABELS[m.methodType] ?? m.methodType;
      btn.addEventListener("click", () => this.opts.onMethodSelected?.(m.methodType));
      container.appendChild(btn);
    }
  }
}

export default PaymentGatewayCheckout;
