# Build context = repo root (monorepo lockfile).
FROM node:22-alpine AS build
RUN corepack enable && corepack prepare pnpm@10.30.2 --activate
WORKDIR /repo
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY frontend ./frontend
RUN for i in 1 2 3 4 5; do pnpm install --frozen-lockfile --filter @icon-manager/frontend && break || (echo "install retry $i" && sleep 5); done
RUN pnpm --filter @icon-manager/frontend build

FROM nginx:1.27-alpine
RUN apk add --no-cache tzdata
COPY --from=build /repo/frontend/dist /usr/share/nginx/html
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]