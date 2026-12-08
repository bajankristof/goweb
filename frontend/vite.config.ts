import { writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

import react from "@vitejs/plugin-react";
import { defineConfig, type Plugin } from "vite";

const keepDist = (): Plugin => ({
  name: "keep-dist",
  apply: "build",
  closeBundle() {
    writeFileSync(new URL("./dist/.gitkeep", import.meta.url), "");
  },
});

const nonce = "NONCEPLACEHOLDER";

const devCSP = [
  "default-src 'self'",
  `script-src 'self' 'nonce-${nonce}'`,
  `style-src 'self' 'nonce-${nonce}'`,
  "img-src 'self' data:",
  "connect-src 'self' ws:",
  "manifest-src 'self'",
  "worker-src 'self'",
  "frame-src 'none'",
  "frame-ancestors 'none'",
  "object-src 'none'",
  "base-uri 'self'",
  "form-action 'self'",
].join("; ");

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), keepDist()],
  html: {
    cspNonce: nonce,
  },
  server: {
    host: true,
    port: 5173,
    strictPort: true,
    allowedHosts: ["goweb.localhost"],
    hmr: {
      clientPort: 80,
    },
    headers: {
      "Content-Security-Policy": devCSP,
    },
  },
  css: {
    preprocessorOptions: {
      scss: {
        loadPaths: [fileURLToPath(new URL("./src/styles", import.meta.url))],
      },
    },
  },
  resolve: {
    alias: {
      "#components": fileURLToPath(
        new URL("./src/components", import.meta.url),
      ),
      "#hooks": fileURLToPath(new URL("./src/hooks", import.meta.url)),
      "#pages": fileURLToPath(new URL("./src/pages", import.meta.url)),
    },
  },
  build: {
    rolldownOptions: {
      input: {
        main: fileURLToPath(new URL("./index.html", import.meta.url)),
        sw: fileURLToPath(new URL("./src/sw.ts", import.meta.url)),
      },
      output: {
        // Place sw.js at the dist root with no hash; everything else
        // keeps Vite's default hashed location under /assets/.
        entryFileNames: (chunk) =>
          chunk.name === "sw" ? "[name].js" : "assets/[name]-[hash].js",
      },
    },
  },
});
