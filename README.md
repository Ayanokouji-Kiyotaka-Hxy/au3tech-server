# AU3Tech Server

本仓库以 Monorepo 方式管理后端、后台管理前端和项目部署配置。

## 目录

```text
backend/        Go 后端服务
frontend/       Vue 3 后台管理前端
docs/           设计与开发文档
docker-compose.yml
db/migration/          Flyway 数据库版本迁移脚本
```

客户端开发请参阅[客户端接口文档](./docs/客户端接口文档.md)及[更新记录](./docs/客户端接口文档更新记录.md)。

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

启动顺序为 MySQL → Flyway → 后端 → 前端。Flyway 迁移成功后后端才会启动；迁移失败时应先查看 Flyway 日志：

```powershell
docker compose run --rm flyway info
docker compose logs flyway
```

全新 MySQL 数据卷会自动执行：

- `V1__initial_schema.sql`：创建业务表
- `V2__seed_admin.sql`：创建唯一的初始管理员账号

初始化数据不再包含素材、分类、标签、机器配置或普通用户。

> 如果是已经运行过旧版 `docker-entrypoint-initdb.d` 脚本的数据库，Compose 会通过 `baseline-on-migrate` 将现有结构标记为 V1，保留线上数据，仅从 V2 开始执行。升级前仍应先备份数据库。

### 以后如何修改数据库结构

Flyway 按文件名中的版本号严格向前执行。不要修改已经在任何共享环境中执行过的 `V1__...sql`、`V2__...sql` 等文件，新增变更时创建更大的版本号，例如：

```text
db/migration/V3__add_users_status.sql
```

```sql
ALTER TABLE `users`
    ADD COLUMN `status` TINYINT NOT NULL DEFAULT 1;
```

本地验证：

```powershell
docker compose up -d mysql
docker compose run --rm flyway migrate
docker compose run --rm flyway info
```

部署到线上时，应先备份，随后使用同一份迁移脚本执行：

```powershell
docker compose run --rm flyway validate
docker compose run --rm flyway migrate
```

执行完成后再启动或部署新版本后端。生产环境中的注意事项：

1. 每次修改数据库只增加版本化迁移文件，不直接手工改线上表，也不要重用版本号。
2. 一次迁移尽量只完成一个明确变更，并保证能向后兼容旧版应用。
3. 增删非空字段时拆成兼容变更：先加允许为空的字段 → 发布兼容代码 → 回填数据 → 再增加约束或删除旧字段。
4. 迁移应可在单次事务或可重复部署的步骤中安全执行；MySQL 的多数 DDL 会隐式提交，执行大表 DDL 前应评估锁表时间。
5. 已执行脚本发生 checksum 不一致时不要删除 `flyway_schema_history` 表或随意 `repair`，先排查文件差异；普通回滚应编写一个新的修复迁移。
6. 只有在开发环境确认数据可以丢弃时才运行 `docker compose down -v`；该命令会删除全部数据库数据。

从零重建本地数据库并验证全部迁移：

```powershell
docker compose down -v
docker compose up --build
```
