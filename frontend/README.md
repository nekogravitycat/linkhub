# LinkHub Public Frontend

The pages visitors of short links see on the redirect domain: the password
form for locked links, the "too many requests" page, and the 404 page.

Built with Vue 3, TypeScript, Vite, Tailwind CSS and shadcn-vue.

## How it is served

- Built with `base: "/_/"` and baked into the nginx image
  (`backend/nginx/Dockerfile`), which serves it under `/_/` on the redirect
  domain. Slugs cannot contain `/`, so nothing under `/_/` collides with a
  short link.
- `/_/unlock/<slug>`: password form. The backend redirects locked links here.
  It posts JSON to `/_/api/unlock/<slug>` (nginx rewrites this to the
  backend's `POST /redirect/<slug>/unlock`).
- nginx also serves `index.html` as the error page for 404 and 429 responses,
  keeping the status code. The catch-all route reads the page load's HTTP
  status to show the not-found or rate-limited screen.
- The Content-Security-Policy is injected as a `<meta>` tag at build time
  (see `vite.config.ts`).

## Development

```bash
pnpm install
pnpm dev        # http://localhost:5173/_/unlock/<slug>
```

The dev server proxies `/_/api/unlock/*` to the backend at
`LINKHUB_API_URL` (default `http://localhost:8001`).

```bash
pnpm type-check
pnpm format
pnpm build
```
