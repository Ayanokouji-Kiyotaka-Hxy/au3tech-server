# AU3Tech Server

本仓库以 Monorepo 方式管理后端、后台管理前端和项目部署配置。

## 目录

```text
backend/        Go 后端服务
frontend/       Vue 3 后台管理前端
docs/           设计与开发文档
docker-compose.yml
01-init.sql
02-seed.sql
```

## 本地开发

### 后端

```powershell
cd backend
go test ./...
go run ./cmd/server
```

更多命令见 [`backend/README.md`](./backend/README.md)。

### 前端

```powershell
cd frontend
pnpm install
pnpm dev
```

更多命令见 [`frontend/README.md`](./frontend/README.md)。

## Docker Compose

在仓库根目录运行：

```powershell
docker compose up --build
```
