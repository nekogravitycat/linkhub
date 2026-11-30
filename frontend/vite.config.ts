import tailwindcss from "@tailwindcss/vite"
import vue from "@vitejs/plugin-vue"
import path from "node:path"
import { type Plugin, defineConfig } from "vite"

// Content-Security-Policy for the built pages. It is a <meta> tag rather than
// an nginx header because add_header in a location would drop the security
// headers inherited from the http block. frame-ancestors cannot be set via
// <meta>; nginx's X-Frame-Options covers framing instead.
const CSP = [
  "default-src 'self'",
  "script-src 'self'",
  // reka-ui and Vue style bindings set inline style attributes.
  "style-src 'self' 'unsafe-inline'",
  "img-src 'self' data:",
  "connect-src 'self'",
  "object-src 'none'",
  "base-uri 'none'",
  "form-action 'self'",
].join("; ")

// Build-only: the dev server relies on inline scripts and an HMR websocket.
function cspMeta(): Plugin {
  return {
    name: "linkhub-csp-meta",
    apply: "build",
    transformIndexHtml: () => [{ tag: "meta", attrs: { "http-equiv": "Content-Security-Policy", content: CSP }, injectTo: "head-prepend" }],
  }
}

// https://vite.dev/config/
export default defineConfig({
  // Served by nginx under /_/ on the redirect domain. Slugs cannot contain "/",
  // so nothing under /_/ can collide with a short link.
  base: "/_/",
  plugins: [vue(), tailwindcss(), cspMeta()],
  resolve: {
    alias: {
      "@": path.resolve(import.meta.dirname, "./src"),
    },
  },
  server: {
    // Mirror nginx in development: /_/api/unlock/<slug> -> backend /redirect/<slug>/unlock.
    proxy: {
      "/_/api/unlock": {
        target: process.env.LINKHUB_API_URL ?? "http://localhost:8001",
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/_\/api\/unlock\/([^/?]+)/, "/redirect/$1/unlock"),
      },
    },
  },
})
