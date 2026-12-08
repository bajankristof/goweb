import { CSPProvider } from "@goweb/ui";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { RouterProvider } from "react-router/dom";

import "./index.css";
import { createRouter } from "./router";

const queryClient = new QueryClient();
const router = createRouter(queryClient);

const $root = document.getElementById("root");
if (!$root) {
  throw new Error("Root element not found");
}

const nonce = document.querySelector<HTMLMetaElement>(
  'meta[property="csp-nonce"]',
)?.nonce;

createRoot($root).render(
  <StrictMode>
    <CSPProvider nonce={nonce}>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </CSPProvider>
  </StrictMode>,
);

if (import.meta.env.PROD && "serviceWorker" in navigator) {
  window.addEventListener("load", () => {
    navigator.serviceWorker
      .register("/sw.js", { type: "module", scope: "/" })
      .catch((error) => {
        console.error("Service worker registration failed", error);
      });
  });
}
