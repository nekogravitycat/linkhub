import tailwindcss from "@tailwindcss/vite"
import { type Plugin, defineConfig } from "vite"

// Content-Security-Policy for the built pages. It is a <meta> tag rather than
// an nginx header because add_header in a location would drop the security
// headers inherited from the http block. frame-ancestors cannot be set via
// <meta>; nginx's X-Frame-Options covers framing instead.
const CSP = [
  "default-src 'self'",
  "script-src 'self'",
  "style-src 'self'",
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

// Dev-only: mirror nginx, which answers a locked /<slug> with unlock.html.
// Every /<slug> shows the form here; the backend decides on submit.
function shortLinkPages(): Plugin {
  return {
    name: "linkhub-short-link-pages",
    apply: "serve",
    configureServer(server) {
      server.middlewares.use((req, _res, next) => {
        if (req.url && /^\/[a-zA-Z0-9_-]+(\?.*)?$/.test(req.url)) req.url = "/_/unlock.html"
        next()
      })
    },
  }
}

// https://vite.dev/config/
export default defineConfig({
  // Served by nginx under /_/ on the redirect domain. Slugs cannot contain "/",
  // so nothing under /_/ can collide with a short link.
  base: "/_/",
  plugins: [tailwindcss(), cspMeta(), shortLinkPages()],
  build: {
    // Each page is a separate HTML file that nginx serves as an error page:
    // 401 (locked link) -> unlock.html, 404 -> 404.html, 429 -> 429.html.
    rollupOptions: {
      input: ["unlock.html", "404.html", "429.html"],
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
