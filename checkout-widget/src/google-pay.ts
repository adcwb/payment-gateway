// Google Pay is likewise a tokenized wallet over the card rails, not a
// separate network. Availability is a two-step check: the Google Pay JS API
// script must be loaded by the host page, then `isReadyToPay` confirms the
// browser/device actually supports it. As with Apple Pay, when the
// underlying channel is Stripe, Stripe.js's Payment Request Button drives
// the actual payment sheet — this module only decides whether to render the
// button.

declare global {
  interface Window {
    google?: {
      payments: {
        api: {
          PaymentsClient: new (opts: { environment: "TEST" | "PRODUCTION" }) => {
            isReadyToPay(request: unknown): Promise<{ result: boolean }>;
          };
        };
      };
    };
  }
}

const BASE_REQUEST = {
  apiVersion: 2,
  apiVersionMinor: 0,
  allowedPaymentMethods: [
    {
      type: "CARD",
      parameters: {
        allowedAuthMethods: ["PAN_ONLY", "CRYPTOGRAM_3DS"],
        allowedCardNetworks: ["AMEX", "MASTERCARD", "VISA"],
      },
    },
  ],
};

export async function isGooglePayAvailable(environment: "TEST" | "PRODUCTION" = "PRODUCTION"): Promise<boolean> {
  if (typeof window === "undefined" || !window.google?.payments?.api) return false;
  try {
    const client = new window.google.payments.api.PaymentsClient({ environment });
    const res = await client.isReadyToPay(BASE_REQUEST);
    return !!res.result;
  } catch {
    return false;
  }
}
