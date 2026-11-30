# LinkHub Public Frontend

The pages visitors of short links see on the redirect domain: the password
form for locked links, the "too many requests" page, and the 404 page.

Plain HTML pages styled with Tailwind CSS (shadcn look), built with Vite. Only
the password form ships JavaScript (`src/unlock.ts`, ~1.5 KB gzipped); the
markup renders before it loads. There is no runtime framework dependency.

## How it is served

- Built with `base: "/_/"` and baked into the nginx image
  (`backend/nginx/Dockerfile`). Slugs cannot contain `/`, so nothing under
  `/_/` collides with a short link.
- Each page is a separate HTML file that nginx serves as an error page,
  keeping the original status code. The pages themselves are `internal` and
  cannot be opened by their own URL.
  - `unlock.html` for `401`: the backend answers a locked link with 401, so
    the form appears at the short link's own URL (`/<slug>`) with no extra
    redirect. It posts JSON to `/_/api/unlock/<slug>` (nginx rewrites this to
    the backend's `POST /redirect/<slug>/unlock`) and follows only http(s)
    targets via `location.replace()`.
  - `404.html` and `429.html`: static, no JavaScript.
- Dark mode follows the system theme through a CSS media query.
- The Content-Security-Policy is injected as a `<meta>` tag at build time
  (see `vite.config.ts`).

## Development

```bash
pnpm install
pnpm dev        # http://localhost:5173/<slug> shows the password form
```

Like nginx, the dev server answers any `/<slug>` with `unlock.html` (the
backend decides on submit) and proxies `/_/api/unlock/*` to the backend at
`LINKHUB_API_URL` (default `http://localhost:8001`). The status pages are at
`/_/404.html` and `/_/429.html`.

```bash
pnpm type-check
pnpm format
pnpm build
```
