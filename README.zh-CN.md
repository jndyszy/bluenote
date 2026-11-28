# 小蓝书 — 全栈社交媒体平台

[English](README.md) | **中文**

> **小蓝书** 是本产品的中文名;英文版名为 **BlueNote**(见 [English](README.md))。

一个使用 Go(后端)与 React(前端)构建的全栈社交平台,通过 Docker Compose 在本地运行。

- 🌐 **在线演示:** http://118.178.189.111:8082
- 📖 **文档:** http://118.178.189.111:8083/bluenote/

---

## 目录

- [功能特性](#功能特性)
- [技术栈](#技术栈)
- [架构](#架构)
- [项目结构](#项目结构)
- [数据库设计](#数据库设计)
- [API 参考](#api-参考)
- [快速开始](#快速开始)
- [环境变量](#环境变量)
- [部署](#部署)

---

## 功能特性

- **用户认证** — 基于 JWT 的注册、登录、登出;通过邮箱验证码(OTP)重置密码
- **帖子** — 创建、编辑、删除帖子,支持文字、图片与标签;可见性控制(公开 / 仅关注者 / 私密)
- **社交关系** — 关注 / 取消关注用户;关注列表与粉丝列表
- **信息流** — 两种模式:时间线(基于游标的时间排序)与社区(HackerNews 衰减排序)
- **评论** — 支持嵌套层级评论,软删除
- **点赞** — 点赞 / 取消点赞(在数据库层面保证去重)
- **标签** — 话题标签系统,附带热门标签榜(Redis ZSet)
- **搜索** — 帖子全文搜索(PostgreSQL GIN 索引 + tsvector);用户搜索
- **图片上传** — 最大 10 MB(jpg / png / gif / webp),通过魔数(magic bytes)校验
- **通知** — 点赞、评论、回复的站内通知
- **内容举报** — 举报帖子或评论
- **管理后台** — 举报审核（下架/驳回）、用户管理（封禁/限制发帖/删除）与管理员任免（`admin` / `super_admin`）
- **限流** — 基于 IP 的 Redis 计数器(全局 60 次/分钟;上传 10 次/分钟)
- **推荐用户** — 缓存的用户推荐(Redis,10 分钟 TTL)
- **国际化(i18n)** — 中 / 英双语界面,带语言切换(上下文 + 翻译表)
- **MCP 服务** — 一个 [MCP](https://modelcontextprotocol.io) 服务(`mcp/`),把 REST API 暴露为工具,让 AI 助手可直接操作平台

---

## 技术栈

### 后端

| 组件       | 技术                         |
|------------|------------------------------|
| 语言       | Go 1.25                      |
| Web 框架   | Gin v1.11                    |
| ORM        | GORM v1.31                   |
| 数据库     | PostgreSQL 15                |
| 缓存       | Redis 7(go-redis v9)        |
| 认证       | JWT HS256(golang-jwt v5)    |
| UUID       | google/uuid v1.6             |
| 邮件       | Gmail SMTP                   |

### 前端

| 组件       | 技术                         |
|------------|------------------------------|
| 框架       | React 19                     |
| 语言       | TypeScript 5.9               |
| 路由       | React Router v7              |
| 构建工具   | Vite 7                       |
| 样式       | 原生 CSS + React 行内样式(无 UI 框架) |

### 基础设施

| 组件        | 技术                               |
|-------------|------------------------------------|
| 反向代理    | Nginx(alpine)                     |
| 容器化      | Docker Compose                     |
| 运行平台    | 本地(Docker Desktop / Docker Engine) |

---

## 架构

```
客户端(浏览器)
      │
      ▼
  Nginx :80 ──── /assets/*  ──► 静态文件(构建后的 React SPA)
               ── /api/*     ──► Go 后端 :8080
               ── /uploads/* ──► Go 后端 :8080(文件服务)
               ── /*         ──► index.html(SPA 兜底)

  Go 后端 :8080
      │
      ├── 路由(Gin)
      ├── 中间件(JWT 认证 + 限流)
      ├── 控制器 → 服务层 → DAO
      │
      ├── PostgreSQL 15  (持久化数据)
      └── Redis 7        (JWT 黑名单、限流、缓存、OTP)
```

### 后端分层架构

```
HTTP 请求
    ↓
router/router.go         ← Gin 路由注册
    ↓
middleware/auth.go       ← JWT 校验 + Redis 黑名单检查
middleware/ratelimit.go  ← 基于 IP 的 Redis 限流
    ↓
controller/              ← 请求解析、响应封装
    ↓
service/                 ← 业务逻辑、错误处理
    ↓
dao/                     ← 通过 GORM 执行 SQL 查询
    ↓
PostgreSQL / Redis
```

---

## 项目结构

```
/
├── docker-compose.yml          # 4 个核心服务 + 可选 mcp profile
├── .env.example                # 环境变量模板
├── .env                        # 本地配置(从 .env.example 复制)
├── init.sql                    # 基础数据库表结构、索引、视图、触发器
│
├── backend/
│   ├── Dockerfile              # 多阶段:golang:1.25-alpine → alpine:3.21
│   └── my-backend/
│       ├── main.go
│       ├── go.mod / go.sum
│       ├── router/router.go    # 所有路由定义
│       ├── controller/         # HTTP 处理器
│       ├── service/            # 业务逻辑
│       ├── dao/                # 数据访问层
│       ├── model/              # GORM 结构体
│       ├── middleware/         # 认证 + 限流
│       ├── utils/              # JWT、邮件工具
│       └── conf/               # 数据库与 Redis 初始化
│
├── frontend/
│   ├── Dockerfile              # 多阶段:node:22-alpine → nginx:alpine
│   ├── nginx.conf              # SPA 兜底 + /api 代理
│   └── my-app/
│       └── src/
│           ├── router/         # React Router 路由
│           ├── pages/          # 页面组件(含管理后台)
│           ├── components/     # 公共组件(PostCard、Logo)
│           ├── api/            # API 客户端层
│           ├── context/        # LanguageContext(i18n)
│           ├── types/          # TypeScript 接口定义
│           └── i18n/           # 翻译文案(中 / 英)
│
└── mcp/                        # MCP 服务 —— 把 REST API 封装为 MCP 工具
    ├── Dockerfile
    └── src/index.ts
```

### 子项目文档

各部分都有自己的 README,包含更详细的说明:

- [`backend/my-backend/README.md`](backend/my-backend/README.md) —— Go 后端:架构、设计决策、完整接口清单
- [`frontend/my-app/README.md`](frontend/my-app/README.md) —— React 前端:功能、实现要点
- [`mcp/README.md`](mcp/README.md) —— MCP 服务:工具、配置、连接方式
- [`部署指南.md`](部署指南.md) —— 中文本地部署与运维指南

完整用户文档见文档站:**http://118.178.189.111:8083/bluenote/**

---

## 数据库设计

### 数据表

| 表              | 主键                           | 说明                                     |
|-----------------|--------------------------------|------------------------------------------|
| `users`         | `user_id`(UUID)               | 用户账号                                 |
| `posts`         | `post_id`(UUID)               | 帖子,支持软删除与可见性控制             |
| `comments`      | `comment_id`(UUID)            | 嵌套评论,支持软删除                     |
| `follows`       | `(follower_id, followee_id)`   | 关注关系                                 |
| `likes`         | `(user_id, post_id)`           | 帖子点赞(通过复合主键去重)             |
| `tags`          | `tag_id`(UUID)                | 话题标签                                 |
| `post_tags`     | `(post_id, tag_id)`            | 帖子 ↔ 标签 多对多关系                   |
| `reports`       | `report_id`(UUID)             | 内容举报(同一举报人对同一对象唯一)     |
| `notifications` | `notification_id`(UUID)       | 点赞 / 评论 / 回复 通知                  |

### 视图

| 视图           | 说明                                              |
|----------------|---------------------------------------------------|
| `user_stats`   | 每位用户的统计:帖子数、评论数、关注数、粉丝数     |
| `post_details` | 每条帖子的聚合:点赞数、评论数、作者               |

### 关键设计决策

- `posts` 与 `comments` 采用 **软删除**,通过 `deleted_at` 时间戳标记(NULL 表示有效)
- `posts.content_tsv` 支持 **全文搜索**(TSVECTOR、GIN 索引,由触发器使用 `to_tsvector('simple', content)` 自动更新)
- `follows`、`likes`、`post_tags` 使用 **复合主键**,在数据库层面防止重复
- 针对 `deleted_at IS NULL` 的 **部分索引**,提升有效记录的查询效率
- 评论表通过 `parent_id` 自引用实现 **嵌套评论**
- **可见性控制**:`'public'` | `'followers'` | `'private'`,在 DAO 查询中强制执行

---

## API 参考

### 公开接口

| 方法   | 路径                                  | 说明                          |
|--------|---------------------------------------|-------------------------------|
| `POST` | `/api/register`                       | 创建新账号                    |
| `POST` | `/api/login`                          | 登录,返回 JWT                |
| `POST` | `/api/auth/password-reset/send-code`  | 向邮箱发送密码重置验证码      |
| `POST` | `/api/auth/password-reset/confirm`    | 使用验证码重置密码            |

### 需认证接口(需携带 Bearer JWT)

#### 认证
| 方法     | 路径          | 说明                                        |
|----------|---------------|---------------------------------------------|
| `POST`   | `/api/logout` | 使令牌失效(将 JTI 加入 Redis 黑名单)      |

#### 信息流
| 方法   | 路径              | 说明                                                              |
|--------|-------------------|-------------------------------------------------------------------|
| `GET`  | `/api/feed/home`  | 首页信息流:用户卡片、帖子、热门标签、推荐用户                    |
| `GET`  | `/api/feed/posts` | 分页帖子(`?sort=timeline\|community&cursor=...&limit=...`)       |

#### 帖子
| 方法     | 路径                                              | 说明                               |
|----------|---------------------------------------------------|------------------------------------|
| `POST`   | `/api/posts`                                      | 创建帖子(内容、图片、标签、可见性) |
| `PUT`    | `/api/posts/:id`                                  | 编辑帖子                           |
| `DELETE` | `/api/posts/:id`                                  | 软删除帖子                         |
| `POST`   | `/api/posts/:id/like`                             | 点赞帖子                           |
| `DELETE` | `/api/posts/:id/like`                             | 取消点赞                           |
| `GET`    | `/api/posts/:id/comments`                         | 获取评论(嵌套)                   |
| `POST`   | `/api/posts/:id/comments`                         | 创建评论(可选 `parent_id`)       |
| `DELETE` | `/api/posts/:id/comments/:comment_id`             | 删除评论                           |
| `POST`   | `/api/posts/:id/report`                           | 举报帖子                           |
| `POST`   | `/api/posts/:id/comments/:comment_id/report`      | 举报评论                           |

#### 用户与社交
| 方法     | 路径                                  | 说明                                  |
|----------|---------------------------------------|---------------------------------------|
| `GET`    | `/api/users/:id`                      | 获取用户主页 + 帖子                   |
| `GET`    | `/api/users/:id/following`            | 获取该用户关注的人                     |
| `GET`    | `/api/users/:id/followers`            | 获取该用户的粉丝                       |
| `POST`   | `/api/users/:id/follow`               | 关注用户                              |
| `DELETE` | `/api/users/:id/follow`               | 取消关注                              |
| `PUT`    | `/api/users/me`                       | 更新自己的资料                        |
| `DELETE` | `/api/users/me`                       | 删除账号                              |
| `POST`   | `/api/users/me/password/send-code`    | 发送修改密码验证码                     |
| `POST`   | `/api/users/me/password/confirm`      | 使用验证码确认修改密码                 |

#### 搜索、标签与上传
| 方法   | 路径                     | 说明                                   |
|--------|--------------------------|----------------------------------------|
| `GET`  | `/api/search/users`      | 按名称搜索用户                         |
| `GET`  | `/api/search/posts`      | 帖子全文搜索                           |
| `GET`  | `/api/tags/:name/posts`  | 指定标签下的帖子                       |
| `POST` | `/api/upload/image`      | 上传图片(最大 10 MB,10 次/分钟/IP)  |

#### 通知
| 方法   | 路径                               | 说明               |
|--------|------------------------------------|--------------------|
| `GET`  | `/api/notifications`               | 获取全部通知       |
| `GET`  | `/api/notifications/unread-count`  | 获取未读数量       |
| `POST` | `/api/notifications/read-all`      | 全部标记为已读     |

#### 管理后台(需 `admin` / `super_admin` 角色)
| 方法     | 路径                              | 说明                                      |
|----------|-----------------------------------|-------------------------------------------|
| `GET`    | `/api/admin/reports`              | 获取举报列表(`status`、`limit`、`offset`) |
| `POST`   | `/api/admin/reports/:id/resolve`  | 处理举报(`remove` 下架 / `dismiss` 驳回)  |
| `GET`    | `/api/admin/users`                | 查询/搜索用户(`query`、`role`)            |
| `POST`   | `/api/admin/users/:id/ban`        | 封禁用户(禁止登录)                        |
| `POST`   | `/api/admin/users/:id/unban`      | 解除封禁                                  |
| `POST`   | `/api/admin/users/:id/restrict`   | 限制发帖与评论                            |
| `POST`   | `/api/admin/users/:id/unrestrict` | 解除发帖限制                              |
| `DELETE` | `/api/admin/users/:id`            | 永久删除用户                              |
| `DELETE` | `/api/admin/posts/:id`            | 删除任意帖子(内容审核)                    |
| `DELETE` | `/api/admin/comments/:id`         | 删除任意评论(内容审核)                    |
| `POST`   | `/api/admin/users/:id/promote`    | 提升为管理员(仅 `super_admin`)            |
| `POST`   | `/api/admin/users/:id/demote`     | 撤销管理员(仅 `super_admin`)              |

---

## 快速开始

### 前置条件

- [Docker](https://docs.docker.com/get-docker/) 与 Docker Compose
- *(可选)* 一个已启用 [应用专用密码](https://support.google.com/accounts/answer/185833) 的 Gmail 账号 —— 仅用于发送忘记密码 / 修改密码的验证码邮件

### 1. 克隆仓库

```bash
git clone https://github.com/jndyszy/bluenote.git
cd bluenote
```

### 2. 配置环境变量

复制根目录模板并编辑 `.env` 文件:

```bash
cp .env.example .env
```

最小配置示例:

```env
JWT_SECRET=your-secret-key-here
BASE_URL=http://localhost

# 可选:启动时将对应已注册邮箱提升为 super_admin
# ADMIN_EMAIL=admin@example.com

# 可选:仅忘记密码 / 修改密码发验证码邮件时需要
GMAIL_FROM=
GMAIL_PASSWORD=
```

> **提示:** `DATABASE_URL` 与 `REDIS_ADDR` 由 `docker-compose.yml` 自动注入。若通过 `FRONTEND_PORT` 修改了对外端口(例如 `8082`),请同步将 `BASE_URL` 改为带端口的地址(例如 `http://你的IP:8082`)。

### 3. 启动服务

```bash
# 仅启动主站(4 个容器:frontend、app、postgresql、redis)
docker compose up --build -d

# 主站 + MCP 服务一起启动(额外启动 8084 端口的 bluenote-mcp)
docker compose --profile mcp up --build -d
```

容器说明:

| 容器           | 说明                                         | 端口                       |
|----------------|----------------------------------------------|----------------------------|
| `frontend`     | Nginx 提供 React SPA                         | `${FRONTEND_PORT:-80}`(对外)|
| `app`          | Go 后端                                      | `127.0.0.1:8080`(内网)     |
| `postgresql`   | PostgreSQL 15(数据持久化于 `pgdata`)         | 内网                       |
| `redis`        | Redis 7(数据持久化于 `redisdata`)            | 内网                       |
| `bluenote-mcp` | *(可选,`--profile mcp`)* MCP HTTP 服务      | `${MCP_PORT:-8084}`        |

### 4. 打开应用

访问 `http://localhost`(或 `http://localhost:<FRONTEND_PORT>`)。

### 常用命令

```bash
# 查看所有服务日志
docker compose logs -f

# 查看指定服务日志
docker compose logs -f app

# 停止所有服务(若启动了 MCP 请带上 --profile mcp)
docker compose --profile mcp down

# 停止并删除数据卷(清空所有数据)
docker compose --profile mcp down -v

# 修改代码后重新构建单个服务
docker compose up --build app -d
```

---

## 环境变量

| 变量                | 是否必填 | 说明                                                                       |
|---------------------|----------|----------------------------------------------------------------------------|
| `JWT_SECRET`        | 是       | HS256 JWT 签名密钥                                                         |
| `BASE_URL`          | 是       | 上传图片的 URL 前缀(例如 `http://localhost` 或 `http://你的IP:8082`)       |
| `GMAIL_FROM`        | 可选     | 用于发送忘记密码 / 修改密码 OTP 邮件的 Gmail 地址                          |
| `GMAIL_PASSWORD`    | 可选     | Gmail 应用专用密码(不是常规登录密码)                                       |
| `ADMIN_EMAIL`       | 可选     | 超级管理员引导邮箱,后端启动时自动将对应已注册用户提升为 `super_admin`      |
| `FRONTEND_PORT`     | 可选     | 前端 Nginx 宿主机映射端口(默认 `80`)                                       |
| `MCP_PORT`          | 可选     | 使用 `--profile mcp` 时 MCP 服务的宿主机端口(默认 `8084`)                  |
| `POSTGRES_USER`     | 可选     | PostgreSQL 用户名(默认 `admin`)                                            |
| `POSTGRES_PASSWORD` | 可选     | PostgreSQL 密码(默认 `admin`)                                              |
| `POSTGRES_DB`       | 可选     | PostgreSQL 数据库名(默认 `postgres`)                                       |
| `UPLOAD_DIR`        | 可选     | 上传目录路径(默认 `./uploads`)                                             |
| `GOPROXY`           | 可选     | 构建参数:Go 模块代理(国内可填 `https://goproxy.cn,direct`)                 |
| `ALPINE_MIRROR`     | 可选     | 构建参数:Alpine 软件源镜像域名(国内可填 `mirrors.aliyun.com`)              |
| `NPM_REGISTRY`      | 可选     | 构建参数:npm 镜像源(国内可填 `https://registry.npmmirror.com`)             |
| `DATABASE_URL`      | 自动     | 由 `docker-compose.yml` 设置;PostgreSQL 连接串                             |
| `REDIS_ADDR`        | 自动     | 由 `docker-compose.yml` 设置;Redis 地址(`redis:6379`)                      |

---

## Redis 键参考

| 键模式                           | 用途                              | TTL                  |
|----------------------------------|-----------------------------------|----------------------|
| `token:blacklist:{jti}`          | 登出 JWT 黑名单                   | 令牌剩余有效期       |
| `ratelimit:{ip}`                 | 全局 API 限流计数器               | 1 分钟               |
| `ratelimit:upload:{ip}`          | 上传限流计数器                    | 1 分钟               |
| `ratelimit:otp:{email}`          | OTP 发送限流                      | 可配置               |
| `otp:password-reset:{email}`     | 密码重置 OTP                      | 10 分钟              |
| `hot:tags`                       | 热门标签有序集合(ZSet)          | 持久                 |
| `recommend:users:{user_id}`      | 推荐用户缓存                      | 10 分钟              |

---

## 部署

### Docker 镜像细节

**后端**(`backend/Dockerfile`)
- 构建阶段:`golang:1.25-alpine` —— 使用 `CGO_ENABLED=0` 编译为完全静态的二进制(支持 `GOPROXY` 构建参数)
- 运行阶段:`alpine:3.21`,包含 `ca-certificates`、`tzdata` 与 `GIN_MODE=release`(支持 `ALPINE_MIRROR` 构建参数)
- 通过 `-ldflags="-s -w"` 压缩二进制体积

**前端**(`frontend/Dockerfile`)
- 构建阶段:`node:22-alpine` —— 执行 `npm ci` 后 `npm run build`(支持 `NPM_REGISTRY` 构建参数)
- 运行阶段:`nginx:alpine` —— 提供静态资源,并将 `/api/*` 与 `/uploads/*` 代理到后端

**MCP 服务**(`mcp/Dockerfile`)
- 构建与运行阶段:`node:22-alpine` —— 编译 TypeScript 并在 `8084` 端口提供 Streamable HTTP 服务(支持 `NPM_REGISTRY` 构建参数)

> 完整中文部署与运维步骤见 [部署指南.md](部署指南.md)。若公开部署,请设置强 `JWT_SECRET`、修改默认 PostgreSQL 密码、收紧 CORS、将 `BASE_URL` 指向你的域名/IP、启用 SSL/TLS,并备份 `uploads` 数据卷。

---

## 前端页面

| 路由               | 页面             | 是否需登录 |
|--------------------|------------------|:---:|
| `/`                | 登录             | 否  |
| `/register`        | 注册             | 否  |
| `/forgot-password` | 忘记密码         | 否  |
| `/reset-password`  | 重置密码         | 否  |
| `/home`            | 首页信息流       | 是  |
| `/users/:id`       | 用户主页         | 是  |
| `/profile/edit`    | 编辑资料         | 是  |
| `/search`          | 搜索             | 是  |
| `/tags/:name`      | 标签帖子         | 是  |
| `/settings`        | 账号设置         | 是  |
| `/admin`           | 管理后台         | 管理员 |

---

## 许可

本项目仅供个人 / 教育用途。
