# ── build stage ───────────────────────────────────────────────
FROM node:22-alpine AS build
WORKDIR /app
ARG NPM_REGISTRY=
COPY package*.json tsconfig.json ./
RUN if [ -n "$NPM_REGISTRY" ]; then npm config set registry "$NPM_REGISTRY"; fi && \
    if [ -f package-lock.json ]; then npm ci; else npm install; fi
COPY src ./src
RUN npm run build

# ── runtime stage ─────────────────────────────────────────────
FROM node:22-alpine
WORKDIR /app
ARG NPM_REGISTRY=
ENV NODE_ENV=production
COPY package*.json ./
RUN if [ -n "$NPM_REGISTRY" ]; then npm config set registry "$NPM_REGISTRY"; fi && \
    if [ -f package-lock.json ]; then npm ci --omit=dev; else npm install --omit=dev; fi && \
    npm cache clean --force
COPY --from=build /app/dist ./dist
EXPOSE 8084
CMD ["node", "dist/index.js"]
