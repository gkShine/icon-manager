# Build context = repo root (monorepo lockfile).
FROM node:22-alpine AS build
RUN corepack enable && corepack prepare pnpm@10.30.2 --activate
WORKDIR /repo
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY icon-engine ./icon-engine
RUN pnpm install --frozen-lockfile --filter @icon-manager/icon-engine
RUN pnpm --filter @icon-manager/icon-engine build
# Self-contained production bundle (real node_modules copies, no workspace symlinks).
RUN pnpm --filter @icon-manager/icon-engine deploy --prod --legacy /out

FROM node:22-alpine
RUN apk add --no-cache tzdata \
  && mkdir -p /data && chown -R node:node /data
WORKDIR /app
ENV NODE_ENV=production STORAGE_ROOT=/data
COPY --from=build --chown=node:node /out ./
USER node
CMD ["node", "dist/index.js"]