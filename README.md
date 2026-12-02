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

### 使用 VS Code 独立终端启动

在 VS Code 中按 `Ctrl+Shift+B`，默认运行 `dev: all`：

- `dev: all`：同时启动前后端，每个服务使用独立终端
- `dev: backend`：仅启动后端
- `dev: frontend`：仅启动前端

该任务会同时启动：

- 后端：`http://localhost:8080`
- 前端：`http://localhost:5173`

如需单独启动一个服务，按 `Ctrl+Shift+P`，运行 **Tasks: Run Task**，再选择 `dev: backend` 或 `dev: frontend`。

前端首次运行前需要安装依赖：

```powershell
cd frontend
pnpm install
```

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
