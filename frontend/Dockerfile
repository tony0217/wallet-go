FROM node:24.24.0-trixie-slim AS build
WORKDIR /app
COPY package.json package-lock.json .npmrc ./
RUN npm ci
COPY . .
# Vite escribe esta dirección dentro del JavaScript: es pública y se fija al construir.
ARG VITE_API_URL
RUN test -n "$VITE_API_URL" && npm run build && sed -i "s|__API_URL__|$VITE_API_URL|" nginx.conf

FROM nginxinc/nginx-unprivileged:1.30.6-alpine-slim
COPY --from=build /app/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
