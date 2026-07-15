import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// Dev server proxies API calls to a locally running gateway (backend/).
// E2E_BACKEND_PORT lets a future Playwright harness point this at a
// disposable test backend instead of the default :8090 dev instance.
const backendPort = process.env.E2E_BACKEND_PORT || "8090";

export default defineConfig({
  plugins: [react()],
  base: "/console/",
  server: {
    host: "0.0.0.0", // reachable from other devices on the LAN, not just localhost
    port: 5174,
    proxy: {
      "/v1": {
        target: `http://127.0.0.1:${backendPort}`,
        changeOrigin: true,
      },
    },
  },
  preview: {
    host: "0.0.0.0",
    port: 5174,
  },
  build: {
    outDir: "dist",
    sourcemap: false,
  },
});
