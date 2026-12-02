# Icon Manager

私有化企业图标资产管理平台。核心闭环：**公共图标搜索 / SVG 上传 → 预览与安全处理 → 导入企业图标库 → 分类 / 标签 / 收藏 → 选择导出范围 → 生成标准 IconifyJSON → Vue 项目通过 `@iconify/vue` 使用**。

## 架构（三服务 + 远程 DB + 共享存储）

| 组件 | 技术 | 职责 |
| --- | --- | --- |
| `frontend/` | Vue3 + TS + Vite + Element Plus + Pinia + `@iconify/vue` | UI；**绝不 `v-html`，绝不请求公共 Iconify API**，仅渲染本地注册图标 |
| `backend/` | Go (Gin + GORM + JWT) | REST API、认证、元数据、任务编排、存储原始字节；生产镜像以 `go:embed` 内嵌前端 dist 并服务静态文件/SPA fallback。**不解析 SVG/XML，不序列化 IconifyJSON** |
| `icon-engine/` | Node22 + TS + `@iconify/tools` + `saxes` | 无公网端口的 worker：SVG 安全管线、IconifyJSON 构建/校验、上游同步 |
| 远程 MySQL/MariaDB/PostgreSQL | `configs/config.yaml` 的 `database.dsn` | 元数据 + DB 任务队列 `engine_task`（乐观领取 + 租约/心跳/reaper） |
| `data/` / 命名卷 | 文件系统 / Docker volume | `original/ processed/ cache/iconify/ exports/ tmp/`，api 与 engine 共享（compose 部署用命名卷 `icon-manager_icon-data`，本地开发用 `data/` 目录） |
| `configs/` / 命名卷 `icon-config` | bind 型 Docker volume | 配置文件映射：卷内容即宿主机 `configs/` 目录，只读挂载进 api/engine（`/app/configs`） |

任务协议、安全管线与确定性导出的细节见 `docs/`。

## 快速开始（本地三服务）

```bash
cp configs/config.yaml.example configs/config.yaml   # 填 database.dsn / auth.jwt_secret / auth.admin_password
pnpm install

# 三个终端（或分别 make dev-api / dev-engine / dev-web）
(cd backend && go run ./cmd/server)   # :8080  迁移 + 种子管理员
(cd icon-engine && pnpm dev)          # 领取任务
(cd frontend && pnpm dev)             # :5173  代理 /api -> :8080
```

打开 http://localhost:5173 ，用 `configs/config.yaml` 中的 `auth.admin_username` / `auth.admin_password` 登录。

## Docker Compose 部署（本地构建）

容器只跑 `api` / `engine`；**nginx 不进容器**。前端 dist 在多阶段构建中产出并以 `go:embed` 打进 api 二进制，api 在 :8080 同时服务 `/api` 与静态文件/SPA fallback；宿主机外部 nginx 只做反代 + `/assets/` 磁盘缓存。

```bash
cp configs/config.yaml.example configs/config.yaml   # 填数据库与凭证；STORAGE_ROOT 在容器内被覆盖为 /data
make up                       # docker compose -f deploy/compose.yaml up --build -d（api 映射 127.0.0.1:8080，含内嵌前端）
```

配置宿主机 nginx：把 `deploy/nginx/default.conf` 复制进 nginx 的 `conf.d/`（纯代理缓存配置，无需改 root），确认 `proxy_cache_path` 目录存在且 nginx 用户可写，然后 `nginx -t && nginx -s reload`。经外部 nginx 访问 http://localhost:8088 。`api` 与 `engine` 共享命名卷 `icon-data`（实际名 `icon-manager_icon-data`，`down` 不删除）；`configs/` 经 bind 型命名卷 `icon-config` 只读挂载进容器（`CONFIG_FILE=/app/configs/config.yaml`，卷内容即宿主机 `configs/` 目录），改配置后 `docker compose -f deploy/compose.yaml restart api engine` 即生效，无需重建镜像。注意 compose 须在含 `configs/` 的目录下执行（卷设备路径用 `${PWD}/configs` 插值）。

```bash
make logs    # 跟踪日志
make ps      # 服务状态
make down    # 停止
```

## Docker Hub 镜像编排安装（推荐，无需本地构建）

预构建镜像（`latest` 标签，与仓库代码一致）：

| 镜像 | 说明 |
| --- | --- |
| `docker.io/s6733758/icon-manager-api` | Go API（Alpine，非 root 运行）；内嵌前端 dist，同时服务静态文件与 SPA fallback |
| `docker.io/s6733758/icon-manager-engine` | Node22 图标安全处理引擎（无公网端口） |

前置条件：Docker 20.10+ 与 compose v2 插件；**宿主机已安装 nginx**（纯反代 + 静态缓存，不进容器）；一个可达的 MySQL/MariaDB 或 PostgreSQL 实例（先建好库与账号，表结构由 api 启动时自动迁移）。数据库方言由 `database.driver`（`mysql` / `postgres`）指定，留空时按 DSN 自动识别；PostgreSQL 使用 `postgres://user:pass@host:5432/db?sslmode=disable` 形式 DSN（见 `configs/config.yaml.example`）。

### 方式 A：克隆仓库

```bash
git clone https://github.com/gkShine/icon-manager.git
cd icon-manager
cp configs/config.yaml.example configs/config.yaml
vi configs/config.yaml        # 填 database.dsn / auth.jwt_secret / auth.admin_password
docker compose -f deploy/compose.hub.yaml up -d
```

### 方式 B：只下载编排文件（不克隆）

```bash
mkdir -p icon-manager/deploy/nginx icon-manager/configs && cd icon-manager
curl -fsSL https://raw.githubusercontent.com/gkShine/icon-manager/main/deploy/compose.hub.yaml -o deploy/compose.hub.yaml
curl -fsSL https://raw.githubusercontent.com/gkShine/icon-manager/main/deploy/nginx/default.conf -o deploy/nginx/default.conf
curl -fsSL https://raw.githubusercontent.com/gkShine/icon-manager/main/configs/config.yaml.example -o configs/config.yaml
vi configs/config.yaml        # 填三个占位符：数据库 DSN、JWT 密钥、管理员密码
docker compose -f deploy/compose.hub.yaml up -d
```

### 配置宿主机 nginx

把 `deploy/nginx/default.conf` 复制进宿主机 nginx 的 `conf.d/`（或 `sites-enabled/`）。配置为纯反代 + 缓存：`/assets/` 走 `proxy_cache`（7d，命中不回源），其余路径（含 SPA fallback 与 `/api`）反代到 `127.0.0.1:8080`（api 容器的宿主机映射端口）。确认 `proxy_cache_path` 目录（默认 `/var/cache/nginx/icon-manager`）存在且 nginx 用户可写，然后 `nginx -t && nginx -s reload`。

### 访问与验证

- 打开 http://localhost:8088 （宿主机 nginx 监听端口），用 `configs/config.yaml` 的 `auth.admin_username` / `auth.admin_password` 登录。
- 首次启动 api 执行迁移 + 种子管理员（远程 DB 约 1–3 分钟）；engine 等待 api 健康检查通过后才启动，期间 `ps` 显示 starting 属正常。
- 图标文件（original/processed/cache/exports）存于命名卷 `icon-manager_icon-data`，api 与 engine 共享；`down` 不删卷，`docker volume rm icon-manager_icon-data` 才会清除数据。
- 配置经 bind 型命名卷 `icon-manager_icon-config` 映射（内容即宿主机 `configs/` 目录）；compose 须在含 `configs/` 的目录下执行。

### 常用操作

```bash
docker compose -f deploy/compose.hub.yaml logs -f             # 跟踪日志
docker compose -f deploy/compose.hub.yaml ps                  # 服务状态
docker compose -f deploy/compose.hub.yaml pull && \
docker compose -f deploy/compose.hub.yaml up -d               # 升级到最新镜像
docker compose -f deploy/compose.hub.yaml down                # 停止（不删数据与配置）
```

前端随 api 镜像发布：升级执行 `pull && up -d` 即同时更新 API 与内嵌前端；nginx 缓存键含 URI，哈希文件名变化后自然失效。

修改配置：直接编辑 `configs/config.yaml`（经 icon-config 卷只读挂载进容器），然后重启生效：

```bash
vi configs/config.yaml
docker compose -f deploy/compose.hub.yaml restart api engine
```

### 说明

- 镜像不含任何凭证；数据库 / JWT / 管理员密码均经挂载的 `configs/config.yaml` 注入（优先级：环境变量 > config.yaml > 内置默认值）。
- api 与 engine 均以 uid/gid 1000 运行，共享卷双方可写。若卷由历史 `docker cp`（root）迁移导致写入 permission denied / 导入 500，用一次性容器修复属主：`docker run --rm -v icon-manager_icon-data:/data alpine:3.20 chown -R 1000:1000 /data`。
- 改对外端口：编辑宿主机 nginx 配置中的 `listen`（参考配置为 8088）。
- api 仅绑定宿主机回环 `127.0.0.1:8080`；nginx 与 Docker 不同机时，调整 compose 的 `ports` 绑定与 nginx `proxy_pass` 地址。
- 需要本地构建或改代码时用 `deploy/compose.yaml`（见上一节）。

## 常用命令

```bash
make build         # 编译 engine + frontend
make vet           # go vet + go test
make test-engine   # engine vitest（恶意 SVG fixtures）
make verify FILE=data/exports/gokuai/1.0.0/gokuai.json   # 校验导出（validateIconSet + 逐图标 toSVG + sha256）
```

## 端到端验证 recipe

1. 登录 → 建库 `gokuai`。
2. 上传单色 / 多色 / 恶意 SVG → 轮询任务 → 2 成功（单色转 `currentColor`、多色保留）+ 1 安全错误。
3. 同步公共目录 → 按需缓存 `lucide` → 导入 3 图标（带来源/许可证）。
4. 导出预览（数量 + 许可证警告）→ 创建导出 → `data/exports/gokuai/1.0.0/{gokuai.json,licenses.json,manifest.json}`。
5. `make verify` 校验；同快照同 sha256；同版本异内容 → `EXPORT_VERSION_CONFLICT`。
6. 浏览器「渲染验证」页加载导出 JSON，`addCollection` 离线渲染全部图标（Network 零 `api.iconify.design` 请求）。
7. 无 token 下载 → 401；`kill -9` engine → 租约到期重领幂等完成。

## 安全要点

- 凭据仅在 `configs/config.yaml` / `.env`（均 gitignore，示例见 `configs/config.yaml.example`），日志脱敏；**部署后轮换 DB 密码**。
- 所有 SVG / IconifyJSON 视为不可信：尺寸限制 → `saxes` 预检（拒 DOCTYPE/实体/script/foreignObject，深度≤64、元素≤10k）→ `cleanupSVG` → 条件 `parseColors`（仅单色转 `currentColor`，多色保留）→ `runSVGO` → 再校验。
- 存储 key 一律服务端生成（uuid/hash），绝不用用户文件名；路径守卫拒 `..`/绝对路径，resolve 后校验仍在 root 内。
- 导出确定性：快照唯一输入、稳定键序、无时间戳；版本冲突在完成事务内检查。
- 前端仅经认证 API 取缓存 JSON 后 `addIcon`/`addCollection` 渲染，源码只读 `<pre>`，下载用 axios blob（Bearer）。

## 明确延后（schema 已预留）

图标版本历史 + 上游更新 diff/确认流、操作审计写入、cron 定时同步、`exports/{id}/diff`（501）、许可证审核后台、npm 包导出、RBAC/多用户、Redis、S3、aliases 编辑 UI、语义/中文搜索。