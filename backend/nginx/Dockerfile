# Nginx image for the redirect and API domains, with the public frontend
# (frontend/) baked in. Build from the repository root:
#   docker build -f backend/nginx/Dockerfile .

# ==== Stage 1: Build the public frontend ====
FROM node:24-alpine AS frontend

RUN corepack enable

WORKDIR /app

# Install dependencies first to leverage Docker cache
COPY frontend/package.json frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile

COPY frontend/ ./
RUN pnpm build

# ==== Stage 2: Nginx ====
FROM nginx:alpine

# Drop the stock welcome/50x pages so /index.html is not served as-is.
RUN rm -f /usr/share/nginx/html/index.html /usr/share/nginx/html/50x.html

COPY backend/nginx/nginx.conf /etc/nginx/nginx.conf
# Vite builds with base "/_/", so the app lives under /_/ on the redirect domain.
COPY --from=frontend /app/dist /usr/share/nginx/html/_
