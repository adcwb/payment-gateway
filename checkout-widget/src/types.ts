export type MethodType =
  | "METHOD_TYPE_CARD"
  | "METHOD_TYPE_APPLE_PAY"
  | "METHOD_TYPE_GOOGLE_PAY"
  | "METHOD_TYPE_ALIPAY"
  | "METHOD_TYPE_WECHAT_PAY"
  | "METHOD_TYPE_PAYPAL"
  | "METHOD_TYPE_CRYPTO";

export interface EligibleMethod {
  methodType: MethodType;
  cardNetworks?: string[];
  displayName?: string;
}

export interface CheckoutOptions {
  /** payment-gateway API base URL, e.g. "https://pay.example.com" */
  apiBase: string;
  storeId: string;
  /** ISO country code of the customer. Omit to let the server fall back to the store's default. */
  region?: string;
  /**
   * TEMPORARY: a bearer credential sent with `GET /v1/checkout/methods`.
   * payment-gateway does not yet have a publishable-key scheme (see
   * docs/design/09-web-console-and-checkout-widget.md's documented gap) — a
   * production integration must NOT embed a merchant secret key
   * (`sk-pay-*`) in browser-shipped code. Until a publishable-key endpoint
   * exists, proxy this call through the merchant's own backend instead of
   * setting this field directly in a client bundle.
   */
  authToken?: string;
  onMethodSelected?: (method: MethodType) => void;
}
