import { defineConfig } from "vite";
import path from "node:path";

// Library build: a single self-contained bundle a merchant can drop in with
// <script src="checkout-widget.js"></script>, exposing `window.PaymentGatewayCheckout`.
export default defineConfig({
  build: {
    lib: {
      entry: path.resolve(import.meta.dirname, "src/index.ts"),
      name: "PaymentGatewayCheckout",
      fileName: (format) => (format === "umd" ? "checkout-widget.js" : "checkout-widget.mjs"),
      formats: ["umd", "es"],
    },
    outDir: "dist",
    sourcemap: true,
    rollupOptions: {
      output: { exports: "named" },
    },
  },
});
