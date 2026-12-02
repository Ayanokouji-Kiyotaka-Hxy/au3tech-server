# 前端后台管理开发计划（goserver Admin Console）

> 版本：v1.0（方案稿）｜日期：2026-11-11
> 技术栈：Vue3 + TypeScript + Vite + Vue Router + Pinia + Axios + Element Plus
> 后端：Go 1.27.3（net/http 标准库 + MySQL + JWT）
> 状态：待确认，确认后按任务编号（T0-1 ~ T6-2）逐项执行

---

## 一、项目理解摘要

### 1. 现有 Go 后端模块与接口

后端为标准分层结构（`cmd/server` → `internal/router` → `handler` → `service` → `store` → MySQL），基于 Go 1.22+ 的 `net/http` 路由模式（`GET /api/xx`、`{id}` PathValue），无第三方 Web 框架，依赖仅 `mysql driver / jwt / bcrypt / uuid / godotenv / slog(tint)`。

| 模块 | 现有接口（方法 路径） | 说明 |
| --- | --- | --- |
| 鉴权 User | `POST /api/auth/register`、`POST /api/auth/login` | 登录返回 `{token}`（JWT HS256，24h，claims: userId/role/exp）；注册默认角色即 `admin` |
| 工作台 Dashboard | `GET /api/dashboard` | 返回 4 个计数：assetCount/tagCount/materialCount/categoryCount |
| 素材 Assets | `GET /api/assets`、`GET /api/assets/tags`；标签与素材的 `POST/PUT/DELETE`（admin） | 列表支持 tagIds/type/keyword/page/size 分页筛选；**无单条详情接口** |
| 材料 Materials | 分类树 `GET /api/materials/categories/tree`、特性 `GET /api/materials/features`、列表 `GET /api/materials`、详情 `GET /api/materials/{id}`；分类/材料/工艺方案的 admin CRUD（含 `PUT /api/materials/schemes/{id}/default` 置默认） | 列表支持 categoryId/keyword/locale/page/size；材料含 i18n、featureIds、schemes 嵌套；**特性只有列表、无管理 CRUD** |
| 机器配置 Configs | `GET /api/configs`（**返回 map**）、`GET/PUT/DELETE /api/configs/{machineId}` | 配置含 4 个 JSON 块：axisParams/cameraCalibration/heightCalibration/scannerCalibration；PUT 为 upsert |
| 文件上传 Upload | `POST /api/admin/upload`（admin） | multipart 字段 `file`，10MB，仅图片扩展名（svg/png/jpg/jpeg/webp），返回 `{message,url}`，url 形如 `/uploads/<uuid>.<ext>` |
| 静态资源 | `GET /uploads/*` | 本地 `./uploads` 目录 |

### 2. 鉴权方式

- JWT（HS256），密钥来自 `JWT_SECRET`（**未设置时回退到硬编码默认值，属上线风险**）。
- 中间件 `RequireAdmin` 仅校验 `role == "admin"`，并把 role 写入 context；**所有 GET 列表/详情接口为公开，所有写接口要求 admin**。
- 用户表 `users` 已有 `role` 字段，但注册强制写入 `admin`，**当前为单角色模型，无角色/权限/菜单表**。
- **没有**：`GET /api/auth/me`、用户管理接口、操作日志、字典、刷新 token、修改密码。

### 3. 数据模型（由 SQL 语句反推，DDL 未入库为缺口）

`users`、`asset_tags`、`design_assets`、`design_asset_tags`、`material_categories`、`category_i18n`、`material_features`、`material_feature_i18n`、`materials`、`material_i18n`、`material_material_features`、`material_schemes`、`machine_configs`。

### 4. 可直接复用能力

- 素材库全量 CRUD + 分页筛选 + 标签；材料库全量 CRUD（含 i18n/特性关联/工艺方案）；机器配置 CRUD；工作台统计；图片上传；分类树。
- 后端分页风格统一（`{data,total,page,size}`，page 从 1 起，size 上限 100）。
- 错误风格统一：HTTP 状态码（400/401/403/404/409/422/500）+ `{"error":"文案"}`；删除类接口返回 204。

### 5. 需要补充的能力（缺口）

| 缺口 | 影响 | 应对 |
| --- | --- | --- |
| 无 `GET /api/auth/me` | 布局头部用户信息、角色展示、路由守卫 | 建议新增（最小改动）；退路：前端本地解码 JWT |
| 无用户管理接口 | 标准后台"用户管理"页无法开发 | 建议新增一组最小接口（见第七节） |
| 无操作日志/审计表 | "操作日志"页无法开发 | 可选新增；本期可裁剪 |
| 无字典接口 | 枚举多语言展示 | 前端常量字典先行，后端字典可后补 |
| 无 `GET /api/assets/{id}` | 素材详情页 | 列表已返回全字段，**默认不新增**，可直接用行数据编辑 |
| 无材料特性 CRUD | 特性管理页 | 可选新增；本期先做特性只读展示 |
| 无导入/导出接口 | 导入导出能力 | 导出走前端（CSV/Excel）；导入依赖后端批量接口，本期裁剪 |
| 响应无统一信封 | 前端请求层需兼容 raw data 与 `{error}` 两种形态 | 前端适配层解决，后端暂不改（避免大改） |

---

## 二、信息缺口与假设

### 待确认问题（Q1~Q8）

- Q1：数据库 DDL/迁移文件未入库。各表字段、索引、`users` 是否有 `status` 字段需要确认（影响用户禁用功能）。
- Q2：是否需要"用户管理"页与"操作日志"页（决定第七节后端改动是否纳入本期）。
- Q3：是否需要多角色/细粒度权限（当前仅 `admin` 单角色）。若近期要上多角色，建议本期顺带加权限点字段。
- Q4：前端部署形态：nginx 静态托管 + 反代 `/api`、`/uploads` 到 Go 服务（默认假设），还是独立域名。
- Q5：素材/材料的 `locale` 业务范围（默认假设 `zh` 为主、`en` 可选，表单可编辑 i18n）。
- Q6：上传是否需支持 PDF/zip 等非图片文件（当前后端仅图片，默认按现状）。
- Q7：是否有业务侧原型/优先级要求（默认假设：素材 > 材料 > 机器配置 > 用户 > 日志）。
- Q8：是否需要自动化测试（默认假设：手动冒烟 + 关键页面联调清单，不加 E2E）。

### 本次规划采用的假设

- 登录后前端持 JWT 存 localStorage，axios 拦截器统一注入 `Authorization: Bearer`。
- 页面权限先按"登录态 + 单 admin 角色"实现，菜单/按钮权限用前端配置 + `v-permission` 指令，预留后端权限点扩展位。
- 部署同源（nginx 反代），前端请求用相对路径 `/api`、`/uploads`。
- 字典、操作日志、导入为本期可裁剪项；用户管理为本期推荐项（标准后台必备）。

---

## 三、后台管理系统总体方案

### 1. 前端整体架构

SPA 单页应用：`Vite + Vue3 + TS + Pinia + Vue Router + Axios + Element Plus`。开发期 Vite dev server（5173）proxy `/api`、`/uploads` 到 `http://localhost:8080`。

### 2. 推荐目录结构

```
web-admin/
├─ .env.development / .env.production
├─ vite.config.ts
├─ src/
│  ├─ api/            # auth.ts assets.ts materials.ts configs.ts dashboard.ts upload.ts users.ts audit.ts
│  ├─ types/          # 与后端 model 对齐的 TS 类型（api.d.ts 等）
│  ├─ utils/          # request.ts（axios 封装） jwt.ts format.ts export.ts
│  ├─ stores/         # auth.ts permission.ts app.ts（pinia）
│  ├─ router/         # index.ts routes.ts guard.ts
│  ├─ layout/         # index.vue Sidebar.vue Header.vue Breadcrumb.vue Tabs.vue
│  ├─ views/
│  │  ├─ login/ dashboard/ assets/ materials/ configs/ users/ logs/ profile/ error/
│  ├─ components/
│  │  ├─ ProTable/ FormDialog/ UploadButton/ DictSelect/ JsonEditor/ PageHeader/
│  ├─ directives/     # permission.ts（v-permission）
│  ├─ constants/      # dict.ts menu.ts
│  └─ main.ts / App.vue
```

### 3. 路由组织方式

- `constantRoutes`：`/login`、`/404`、`/403`；`asyncRoutes`：`/`（Layout）下的业务页。
- 当前为静态路由表 + 按角色过滤（单 admin 直接放行）；在 `permission` store 预留"后端返回菜单"的替换点（新增 `GET /api/admin/menus` 后切换为动态 addRoute，本期不实施）。
- 路由 meta：`title / icon / hidden / keepAlive / permission`。

### 4. API 层组织方式

- 按模块一个文件，统一走 `utils/request.ts`。
- 请求层统一处理：token 注入、401 跳登录、204 不解析 JSON、成功返回 raw data、失败按 `{error}` 提示、超时与网络错误兜底。
- 类型层 `types/` 严格对齐后端 JSON（注意后端字段命名不统一，见第十节）。

### 5. 权限控制方式

- 路由级：全局前置守卫校验登录态 + 菜单表过滤。
- 按钮级：`v-permission="['admin']"` 指令（角色维度），预留权限点字符串模式。
- 数据级：后端写接口已由 `RequireAdmin` 兜底，前端只做 UI 层控制，不视为安全边界。

### 6. 通用组件与通用能力划分

| 能力 | 载体 | 优先级 |
| --- | --- | --- |
| 表格分页搜索 | `ProTable` | P0 |
| 表单弹窗校验 | `FormDialog` | P0 |
| 文件上传 | `UploadButton` | P0 |
| 字典/枚举 | `constants/dict.ts` + `DictSelect` | P0（前端常量） |
| JSON 编辑 | `JsonEditor`（机器配置） | P1 |
| 导入导出 | `utils/export.ts`（CSV/Excel 前端导出） | P2 |
| 操作日志页 | `views/logs` | P2（可裁剪） |

---

## 四、页面与路由规划

| 路由 | 页面 | 核心功能 | 依赖接口 | 优先级 |
| --- | --- | --- | --- | --- |
| `/login` | 登录页 | 表单校验、登录、记住登录态 | `POST /api/auth/login` | P0 |
| `/`（Layout） | 布局框架 | 侧边菜单、头部用户区、面包屑、标签页（可选） | `GET /api/auth/me`（新增，退路解码 JWT） | P0 |
| `/dashboard` | 工作台 | 4 个统计卡片、快捷入口、系统信息 | `GET /api/dashboard` | P0 |
| `/assets` | 素材管理 | 列表搜索（keyword/tagIds/type）、分页、标签 CRUD 弹窗、上传、新增/编辑/删除、图片预览 | 素材与标签全部接口 + `POST /api/admin/upload` | P0 |
| `/materials/categories` | 材料分类管理 | 树表格、新增子级/编辑/删除（409 冲突提示：有子分类或被材料引用不可删） | 分类树 + 分类 CRUD | P0 |
| `/materials` | 材料列表 | 搜索（keyword/categoryId/locale）、分页、编辑弹窗（i18n 多语言、featureIds 多选、封面上传）、删除 | 材料 list/create/update/delete + 特性 list + 上传 | P0 |
| `/materials/:id` | 材料详情与工艺方案 | 材料详情展示、方案子表 CRUD、置默认、paramsList 编辑 | 材料 detail + schemes 全组 | P0 |
| `/configs` | 机器配置管理 | map→表格转换、配置编辑（4 个 JSON 块编辑器）、upsert、删除 | configs 全组 | P1 |
| `/users` | 用户管理 | 列表搜索、创建、启用/禁用、重置密码 | `GET/POST/PUT /api/admin/users`（**新增**） | P1 |
| `/logs` | 操作日志 | 分页筛选、操作人/模块/时间 | `GET /api/admin/audit-logs`（**新增，可裁剪**） | P2 |
| `/profile` | 个人中心 | 基本信息、修改密码 | `GET /api/auth/me`、`PUT /api/auth/password`（新增，可裁剪） | P2 |
| `/404` `/403` | 错误页 | 兜底路由 | — | P0 |

---

## 五、权限与通用能力规划

### 登录鉴权、Token 处理、路由守卫

- 登录成功存 token（localStorage + Pinia）；请求层自动注入；登出清理。
- 守卫流程：白名单（`/login`）→ 有 token 放行 → 无 token 跳登录带 redirect；token 过期（401）统一清态跳登录并提示。
- JWT 本地解码工具 `utils/jwt.ts`：解析 userId/role/exp 用于头部展示（`/me` 未上线前为退路）。

### 菜单权限、按钮级权限

- 菜单：前端菜单配置（路由 meta）驱动侧边栏；单角色 admin 全部可见；预留后端菜单接口扩展位。
- 按钮：`v-permission` 指令，本期按角色 `admin` 控制；预留权限点编码模式（如 `assets:create`），待后端加权限点后切换。
- 说明：后端写接口已有 `RequireAdmin` 兜底，前端隐藏按钮仅优化体验。

### 请求封装、统一错误处理、分页搜索

- `utils/request.ts`：baseURL 按环境、超时、请求/响应拦截、401 统一处理、204 空响应、`ElMessage` 统一报错（优先 `error` 字段文案，其次状态码文案）。
- 分页规范：`page/size` 从 1 开始，size 上限 100，响应 `{data,total,page,size}`。
- 搜索规范：`ProTable` 统一搜索表单 → query 参数，重置/回车/防抖。

### 通用表格、表单、弹窗、字典、上传、导入导出

- 先做（P0，阶段 3）：`ProTable`、`FormDialog`、`UploadButton`、`DictSelect`（前端常量字典）。
- 后做（P1/P2）：`JsonEditor`、CSV/Excel 导出、操作日志页、字典后端化、导入。

---

## 六、接口清单与缺口分析

状态列含义：复用 = 后端已存在直接用；新增 = 后端需开发；调整 = 现有接口前端需适配或建议小改。

| 模块 | 页面 | 接口用途 | 方法 | 路径 | 关键请求/响应字段 | 权限要求 | 分页/筛选参数 | 状态 | 必要性说明 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 鉴权 | 登录页 | 登录换 token | POST | `/api/auth/login` | req: email,password；resp: `{token}` | 公开 | — | 复用 | 登录必需 |
| 鉴权 | 布局/个人中心 | 当前用户信息 | GET | `/api/auth/me` | resp: `{id,name,email,role}` | 需登录 | — | 新增 | 头部信息与角色展示；不做则只能本地解 JWT |
| 鉴权 | 用户管理 | 注册（本期建议关闭） | POST | `/api/auth/register` | name,email,password | 公开 | — | 复用/建议收敛 | 公开注册自动成 admin 有风险，建议加开关 |
| 工作台 | 工作台 | 统计卡片 | GET | `/api/dashboard` | resp: `{assetCount,tagCount,materialCount,categoryCount}` | 公开 | — | 复用 | 工作台必需 |
| 素材 | 素材列表 | 素材分页列表 | GET | `/api/assets` | resp: `{data,total,page,size}`；item: id,name,fileURL,tagIds,type,size,thumbnail,metadata,created_at | 公开 | `tagIds`,`type`,`keyword`,`page`,`size` | 复用 | 核心页面 |
| 素材 | 素材列表 | 标签全量列表 | GET | `/api/assets/tags` | resp: `[{id,name}]` | 公开 | — | 复用 | 筛选与表单选项 |
| 素材 | 标签管理 | 创建标签 | POST | `/api/assets/tags` | req: `{name}`；resp: tag | admin | — | 复用 | 标签管理弹窗 |
| 素材 | 标签管理 | 更新标签 | PUT | `/api/assets/tags/{id}` | req: `{name}` | admin | — | 复用 | 标签管理弹窗 |
| 素材 | 标签管理 | 删除标签 | DELETE | `/api/assets/tags/{id}` | 204 | admin | — | 复用 | 标签管理弹窗 |
| 素材 | 素材编辑 | 创建素材 | POST | `/api/assets` | DesignAsset 字段（name,fileURL 必填，tagIds,type,size,thumbnail,metadata） | admin | — | 复用 | 新增弹窗 |
| 素材 | 素材编辑 | 更新素材 | PUT | `/api/assets/{id}` | 同上 | admin | — | 复用 | 编辑弹窗 |
| 素材 | 素材编辑 | 删除素材 | DELETE | `/api/assets/{id}` | 204 | admin | — | 复用 | 删除确认 |
| 素材 | 素材详情 | 单条详情 | GET | `/api/assets/{id}` | DesignAsset | 公开/登录 | — | 新增（可裁剪） | 列表已含全字段，默认不加 |
| 上传 | 所有含图页面 | 文件上传 | POST | `/api/admin/upload` | multipart `file`；resp: `{message,url}` | admin | — | 复用 | 封面/素材文件必需 |
| 材料 | 分类树 | 分类树 | GET | `/api/materials/categories/tree` | 树结构：id,parentId,slug,name,sortOrder,children,i18n | 公开 | `locale` | 复用 | 列表筛选与分类页 |
| 材料 | 分类管理 | 创建分类 | POST | `/api/materials/categories` | parentId,slug,name,sortOrder,i18n | admin | — | 复用 | 分类管理页 |
| 材料 | 分类管理 | 更新分类 | PUT | `/api/materials/categories/{id}` | 同上 | admin | — | 复用 | 分类管理页 |
| 材料 | 分类管理 | 删除分类 | DELETE | `/api/materials/categories/{id}` | 204；冲突 409（有子分类/被引用） | admin | — | 复用 | 分类管理页（409 需友好提示） |
| 材料 | 特性展示 | 特性列表 | GET | `/api/materials/features` | resp: `[{id,slug,iconRef,detailUrl,sortOrder,name,description}]` | 公开 | `locale`（无分页） | 复用 | 材料表单特性多选 |
| 材料 | 特性管理 | 特性 CRUD | POST/PUT/DELETE | `/api/materials/features` 等 | 同特性模型 | admin | 分页可选 | 新增（可裁剪） | 特性管理页；不做则只读 |
| 材料 | 材料列表 | 材料分页列表 | GET | `/api/materials` | resp: `{data,total,page,size}`；item 含 i18n/featureIds/schemes | 公开 | `categoryId`,`keyword`,`locale`,`page`,`size` | 复用 | 核心页面 |
| 材料 | 材料详情 | 材料详情 | GET | `/api/materials/{id}` | Material 全字段 + schemes[] + featureIds + i18n | 公开 | `locale` | 复用 | 详情/编辑页 |
| 材料 | 材料编辑 | 创建材料 | POST | `/api/materials` | categoryId,name,brand,thicknessMm,characteristics,i18n,featureIds,schemes[] | admin | — | 复用 | 编辑弹窗 |
| 材料 | 材料编辑 | 更新材料 | PUT | `/api/materials/{id}` | 同上 | admin | — | 复用 | 编辑弹窗 |
| 材料 | 材料编辑 | 删除材料 | DELETE | `/api/materials/{id}` | 204（级联删方案/关联） | admin | — | 复用 | 删除确认 |
| 工艺方案 | 材料详情页 | 创建方案 | POST | `/api/materials/{id}/schemes` | schemeName,machineId,modeId,processType,laserType,isDefault,paramsList | admin | — | 复用 | 方案子表 |
| 工艺方案 | 材料详情页 | 更新方案 | PUT | `/api/materials/schemes/{schemeId}` | 同上 | admin | — | 复用 | 方案子表 |
| 工艺方案 | 材料详情页 | 删除方案 | DELETE | `/api/materials/schemes/{schemeId}` | 204 | admin | — | 复用 | 方案子表 |
| 工艺方案 | 材料详情页 | 置默认方案 | PUT | `/api/materials/schemes/{schemeId}/default` | 200 | admin | — | 复用 | 方案子表 |
| 机器配置 | 配置列表 | 配置列表 | GET | `/api/configs` | resp: `map[machineId]cfg`（**map 形态**） | 公开 | 无分页 | 复用（前端转数组） | 列表页；量大时可建议改数组+分页 |
| 机器配置 | 配置编辑 | 配置详情 | GET | `/api/configs/{machineId}` | axisParams,cameraCalibration,heightCalibration,scannerCalibration（不存在时返回空配置） | 公开 | — | 复用 | 编辑回显 |
| 机器配置 | 配置编辑 | 保存配置 | PUT | `/api/configs/{machineId}` | 4 个 JSON 块（upsert） | admin | — | 复用 | 保存必需 |
| 机器配置 | 配置编辑 | 删除配置 | DELETE | `/api/configs/{machineId}` | 204 | admin | — | 复用 | 删除确认 |
| 用户 | 用户管理 | 用户分页列表 | GET | `/api/admin/users` | resp: `{data,total,page,size}`；item: id,name,email,role,status,createdAt | 需登录（admin） | `keyword`,`page`,`size` | 新增 | 用户管理页必需 |
| 用户 | 用户管理 | 创建用户 | POST | `/api/admin/users` | name,email,password,role | admin | — | 新增 | 用户管理页必需 |
| 用户 | 用户管理 | 更新用户（状态/角色） | PUT | `/api/admin/users/{id}` | name,role,status | admin | — | 新增 | 启用/禁用与改角色 |
| 用户 | 用户管理 | 重置密码 | PUT | `/api/admin/users/{id}/password` | password | admin | — | 新增 | 标准后台必备 |
| 个人中心 | 个人中心 | 修改自己密码 | PUT | `/api/auth/password` | oldPassword,newPassword | 需登录 | — | 新增（可裁剪） | 个人中心；可后补 |
| 日志 | 操作日志 | 日志分页列表 | GET | `/api/admin/audit-logs` | resp: `{data,total,page,size}`；item: 操作人/模块/动作/时间/IP | admin | `keyword`,`module`,`page`,`size` | 新增（可裁剪） | 操作日志页 |
| 字典 | 全局 | 字典列表 | GET | `/api/admin/dicts` | `[{type,label,value}]` | 公开/登录 | `type` | 新增（可裁剪） | 前端常量先行，后端字典后补 |

---

## 七、少量后端支撑改动清单

> 原则：只做标准后台必需且现有接口无法满足的改动；全部可裁剪，裁剪即对应页面降级或取消。

| # | 改动项 | 涉及层 | 说明与为什么必须改 | 不改影响 |
| --- | --- | --- | --- | --- |
| B1 | `GET /api/auth/me` | Handler + Service + Store（`GetUserByID`） | 布局头部/个人中心/守卫需要当前用户信息；表已存在，无 DDL | 头部用户区与个人中心无法实现（退路：本地解 JWT，仅显示 userId/role） |
| B2 | 用户管理接口组：`GET/POST /api/admin/users`、`PUT /api/admin/users/{id}`、`PUT /api/admin/users/{id}/password` | Handler + Service + Store + DTO + 权限点 | `users` 表已有，仅缺分页查询/更新/改密方法；标准后台必备 | 用户管理页无法开发 |
| B3 | `users` 表加 `status` 字段（如 TINYINT 默认 1） | 数据库小变更 | 启用/禁用需要状态字段；顺带登录校验 status | 用户禁用功能缺失 |
| B4 | 操作日志：新增 `audit_logs` 表 + 写操作中间件记录 + `GET /api/admin/audit-logs` | DB + Middleware + Handler/Service/Store + DTO | 标准后台操作日志页必需 | 操作日志页无法开发（可裁剪） |
| B5 | 安全加固（小改）：`JWT_SECRET` 未配置即启动失败、CORS 白名单、register 开关/默认关闭 | 配置 + 中间件 | 当前默认密钥硬编码、CORS 全放开、公开注册成 admin，均属上线阻断风险 | 不影响页面功能，但上线前必须处理 |
| B6 | `GET /api/assets/{id}` | Handler + Service + Store | 素材详情页；列表已返回全字段，默认**不做** | 详情页用行数据即可，无影响 |
| B7 | 材料特性 CRUD（`/api/materials/features`） | Handler + Service + Store + DTO | 特性管理页；特性当前只读 | 特性管理页不可用（可裁剪） |
| B8 | 字典接口（可选） | DB + Handler/Service/Store | 后端字典；前端常量可先行替代 | 无影响（可裁剪） |
| B9 | 错误码规范（可选，延后） | `pkg/response` | 统一 `{code,message,data}` 信封涉及所有 handler，改动面大，建议延后；前端适配层先行 | 无影响 |

**建议节奏**：B1 在阶段 2 前完成；B2/B3 在阶段 4 的 T4-7 前完成；B4/B7/B8 可选；B5 在阶段 6 上线前完成。

---

## 八、分阶段开发计划与任务清单

### 阶段 0：项目调研与前端方案确认

| 编号 | 任务 | 前置依赖 | 目标与前端主要改动 | 依赖接口 | 后端支撑 | 交付物与验收标准 | 风险/注意 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| T0-1 | 后端调研与接口清单 | 无 | 通读 Go 代码，产出本计划（接口/模型/鉴权/缺口） | 全部 | 无 | 交付：本计划文档；验收：接口清单与代码一致 | 已在本次完成 |
| T0-2 | 方案确认与信息补充 | T0-1 | 确认 Q1~Q8 答案与优先级 | 无 | 无 | 交付：确认版计划；验收：Q1~Q8 全部有结论 | 未确认前不进入阶段 1 |
| T0-3 | 后端接口决策与排期 | T0-2 | 确认 B1~B9 哪些纳入本期，与后端约定交付时间 | 无 | 触发 B1~B9 开发 | 交付：后端改动排期表；验收：后端交付日期明确 | B2/B3 影响 T4-7 |

### 阶段 1：前端工程初始化与基础框架

| 编号 | 任务 | 前置依赖 | 目标与前端主要改动 | 依赖接口 | 后端支撑 | 交付物与验收标准 | 风险/注意 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| T1-1 | 工程初始化 | T0-2 | Vite + Vue3 + TS + Router + Pinia + Axios + Element Plus，创建 `web-admin` 目录结构与 ESLint/Prettier | 无 | 无 | 交付：可启动工程；验收：`dev` 启动、EP 组件渲染、目录符合第三节 | 统一 Node ≥18 |
| T1-2 | 请求封装与代理 | T1-1 | `utils/request.ts`：baseURL、token 注入、401 统一处理、204 不解析、raw/`{error}` 适配、超时；vite proxy `/api`、`/uploads` | 任意一个 GET 接口验证 | 无 | 交付：request 工具；验收：请求 `/api/dashboard` 成功、401 触发登出跳转 | 后端字段命名不一致提前在 types 标注 |
| T1-3 | API 层与类型定义 | T1-1 | `api/*.ts`、`types/*.ts` 对齐后端 model | 全部复用接口 | 无 | 交付：API 模块 + 类型；验收：TS 编译通过、类型与后端 JSON 对齐 | 素材 `created_at` 与材料 `createdAt` 命名不统一 |

### 阶段 2：登录鉴权、布局、菜单与路由权限

| 编号 | 任务 | 前置依赖 | 目标与前端主要改动 | 依赖接口 | 后端支撑 | 交付物与验收标准 | 风险/注意 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| T2-1 | 登录页与登录态 | T1-2 | 登录表单校验、token 存 localStorage + Pinia、登出、`utils/jwt.ts` 解码 | `POST /api/auth/login` | B1（/me）可并行 | 交付：登录页；验收：登录成功进工作台、刷新保持、登出清 token | JWT 默认密钥仅开发期 |
| T2-2 | 布局框架 | T1-1 | Layout：侧边菜单、头部用户区、面包屑、标签页（可选）、折叠 | B1 或 JWT 解码 | B1 | 交付：布局；验收：菜单导航正常、404 兜底 | 菜单配置先行 |
| T2-3 | 路由守卫与菜单权限 | T2-1、T2-2 | 守卫（登录校验/白名单/redirect）、菜单按角色过滤、`stores/permission` 预留动态菜单扩展位 | 无 | 无 | 交付：守卫 + 菜单过滤；验收：未登录访问受保护页跳登录 | 单角色 admin，逻辑从简 |
| T2-4 | 按钮级权限指令 | T2-3 | `v-permission` 指令（角色模式，预留权限点模式） | 无 | 无 | 交付：指令；验收：非 admin 隐藏写操作按钮 | 后端仍兜底 |
| T2-5 | 401/超时闭环 | T2-1 | 401 统一清态跳登录带 redirect、超时提示、环境切换 | 无 | 无 | 交付：异常闭环；验收：过期 token 自动跳登录并提示 | 与 T1-2 联动 |

### 阶段 3：通用后台能力与通用组件

| 编号 | 任务 | 前置依赖 | 目标与前端主要改动 | 依赖接口 | 后端支撑 | 交付物与验收标准 | 风险/注意 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| T3-1 | ProTable 通用表格 | T1-3 | 分页/搜索表单/工具栏/loading/空态/列插槽，对接 `{data,total,page,size}` | 素材列表 | 无 | 交付：ProTable；验收：T4-2 直接复用 | size 上限 100 |
| T3-2 | FormDialog 表单弹窗 | T1-3 | schema 驱动、校验、新增/编辑双模式、提交 loading | 标签接口 | 无 | 交付：FormDialog；验收：标签编辑复用 | 统一校验规则 |
| T3-3 | 字典与枚举 | T1-3 | `constants/dict.ts`（type、locale、processType 等）+ `DictSelect` | 无 | B8（后补） | 交付：字典常量 + 组件；验收：select 选项集中管理 | 前端常量先行 |
| T3-4 | UploadButton 上传组件 | T1-2 | 对接 `/api/admin/upload`、类型/大小限制、预览、回填 url | 上传接口 | 无 | 交付：组件；验收：上传成功回填 url、失败提示 | 后端 10MB/仅图片 |
| T3-5 | 导出与规范沉淀 | T3-1 | CSV/Excel 前端导出工具、loading/错误/分页规范文档 | 素材/材料列表 | 无 | 交付：export 工具 + 规范；验收：素材列表导出 CSV | 导入需后端批量接口，本期裁剪 |

### 阶段 4：业务模块页面开发

| 编号 | 任务 | 前置依赖 | 目标与前端主要改动 | 依赖接口 | 后端支撑 | 交付物与验收标准 | 风险/注意 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| T4-1 | 工作台 | T2-2 | 统计卡片 + 快捷入口 + 模块链接 | `GET /api/dashboard` | 无 | 交付：工作台；验收：4 计数正确、入口跳转正常 | 数据量小，简单实现 |
| T4-2 | 素材管理 | T3-1~T3-4 | 列表（keyword/tagIds/type 搜索）、标签 CRUD、上传、新增/编辑/删除、图片预览 | 素材+标签全组+上传 | 无 | 交付：素材页；验收：完整 CRUD 流程通过、空态/错误态正确 | 无详情接口，编辑用行数据 |
| T4-3 | 材料分类管理 | T3-1、T3-2 | 树表格、新增子级/编辑/删除、409 冲突提示 | 分类树+CRUD | 无 | 交付：分类页；验收：树操作正确、409 有友好提示 | 删除保护 409 文案 |
| T4-4 | 材料列表与编辑 | T3-1~T3-4、T4-3 | 列表（keyword/categoryId/locale）、编辑弹窗（i18n、featureIds 多选、封面）、删除 | 材料 list/create/update/delete + 特性 + 上传 | 无 | 交付：材料列表页；验收：CRUD、i18n 保存、特性关联正确 | i18n map 字段结构 |
| T4-5 | 材料详情与工艺方案 | T4-4 | 详情展示、方案子表 CRUD、置默认、paramsList 编辑 | detail + schemes 全组 | 无 | 交付：详情页；验收：方案 CRUD 正确、默认方案唯一 | 置默认后刷新列表 |
| T4-6 | 机器配置管理 | T3-1、T3-2 | map→数组转换、JSON 编辑器（4 块）、upsert、删除 | configs 全组 | 无 | 交付：配置页；验收：JSON 非法被拦截、保存生效 | list 返回 map 需转换 |
| T4-7 | 用户管理 | T3-1、T3-2、B2/B3 完成 | 列表搜索、创建、启用/禁用、重置密码 | 用户管理新增接口 | B2、B3 | 交付：用户页；验收：全流程联调通过 | 依赖后端交付，可后移 |
| T4-8 | 操作日志页 | T3-1、B4 完成 | 日志分页筛选 | 日志接口 | B4 | 交付：日志页；验收：筛选与分页正确 | 可裁剪 |
| T4-9 | 个人中心 | T2-1、B1 | 基本信息、修改密码 | /me、改密接口 | B1、B9 可选 | 交付：个人中心；验收：信息展示与改密成功 | 可裁剪 |

### 阶段 5：前后端联调、测试与验收

| 编号 | 任务 | 前置依赖 | 目标与前端主要改动 | 依赖接口 | 后端支撑 | 交付物与验收标准 | 风险/注意 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| T5-1 | 接口全量联调冒烟 | 阶段 4 全部 | 逐页面主流程过接口，记录差异 | 全部 | 修复联调问题 | 交付：联调记录；验收：主流程零阻塞缺陷 | 预留后端缓冲时间 |
| T5-2 | 边界与错误处理测试 | T5-1 | 401/403/404/409/422、超时、空态、大分页、并发删除 | 全部 | 无 | 交付：测试清单；验收：异常均有友好提示 | 409 文案展示 |
| T5-3 | 构建与部署验证 | T5-2 | `vite build`、产物部署说明（nginx 反代 `/api`、`/uploads`） | 无 | 无 | 交付：构建产物 + 部署说明；验收：生产包运行正常 | 路径与 CORS 同源化 |
| T5-4 | 验收清单核对 | T5-3 | 按本计划验收标准逐项核对、缺陷修复 | 全部 | 修复遗留 | 交付：验收报告；验收：全部 P0 项通过 | 用户签字确认 |

### 阶段 6：上线准备与后续迭代

| 编号 | 任务 | 前置依赖 | 目标与前端主要改动 | 依赖接口 | 后端支撑 | 交付物与验收标准 | 风险/注意 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| T6-1 | 上线准备 | T5-4 | 环境变量、CORS 白名单、JWT_SECRET 加固、注册开关确认 | 无 | B5 | 交付：上线检查单；验收：安全检查项全部通过 | 默认密钥必须下线 |
| T6-2 | 后续迭代规划 | T6-1 | RBAC 多角色/权限点、后端菜单、字典、审计完善、导入、自动化测试 | 无 | B7/B8 | 交付：迭代 backlog；验收：排期明确 | 不在本期范围 |

---

## 九、推荐执行顺序与里程碑

### 总任务顺序表

`T0-1 → T0-2 → T0-3 → T1-1 → T1-2/T1-3 → T2-1 → T2-2 → T2-3 → T2-4 → T2-5 → T3-1~T3-5 → T4-1 → T4-2/T4-3 → T4-4 → T4-5 → T4-6 → T4-7 → T4-8/T4-9 → T5-1 → T5-2 → T5-3 → T5-4 → T6-1 → T6-2`

### 可并行任务

- `T1-2` 与 `T1-3` 可并行（请求层与 API/类型层）。
- `T3-1/T3-2/T3-4` 可并行（通用组件互不依赖）。
- `T4-2（素材）` 与 `T4-3（分类）` 可并行；`T4-6（配置）` 可与 T4-2/T4-3 并行。
- 后端改动 B1~B4 与阶段 1~3 并行开发，避免阻塞 T4-7/T4-8。
- `T4-8/T4-9` 可裁剪或后置。

### 里程碑节点

- M0：方案确认（T0-2/T0-3 完成）。
- M1：工程与请求层可用，登录闭环（阶段 1+2 完成）。
- M2：通用组件库就绪（阶段 3 完成）。
- M3：核心业务页面可用：素材 + 材料（分类/列表/方案）+ 配置（T4-1~T4-6）。
- M4：全量联调与验收通过（阶段 5）。
- M5：上线（阶段 6）。

### 联调顺序

`auth/dashboard → assets → materials/categories → materials/schemes → configs → users → audit logs`。前五组全部复用已有接口，可在阶段 4 内即做即联调；users/audit 需等后端交付。

### 优先级建议

- P0（先做）：T2-1~T2-5、T3-1~T3-4、T4-1~T4-6。
- P1：T4-7 用户管理、T4-9 个人中心、T3-5 导出。
- P2（可裁剪）：T4-8 操作日志、B4/B7/B8、导入、RBAC 增强。

---

## 十、风险与建议

| 风险类别 | 具体风险 | 规避方式 |
| --- | --- | --- |
| 接口风险 | 列表 GET 接口公开（无鉴权），后台读接口可直接复用但存在数据暴露 | 前端仅视其为现状；如需收紧，B5 阶段统一加登录校验（需评估影响面） |
| 接口风险 | `GET /api/configs` 返回 map，无分页 | 前端转数组展示；量大时再建议后端改数组+分页（标"调整"） |
| 接口风险 | 无素材详情接口、无特性 CRUD | 编辑用列表行数据；特性只读；需管理时走 B6/B7 |
| 权限风险 | 单 `admin` 角色，无 RBAC/权限点；`JWT_SECRET` 默认硬编码；CORS 全放开；注册开放成 admin | 前端先角色级权限，预留权限点扩展；B5 上线前必须完成；注册加开关 |
| 页面联调风险 | 本地 DB 数据少，边界态（空分类、被引用分类删除）难覆盖 | 联调前准备种子数据与异常用例；409/422 用例逐条验证 |
| 字段不一致风险 | 素材 `created_at/updated_at`（snake_case）与材料 `createdAt/updatedAt` 不一致；配置为 RawMessage | types 层严格按实际响应定义，禁止臆造；用后端实际响应抽样校验类型 |
| 上传风险 | 上传仅图片、10MB，返回相对路径 `/uploads/...` | UploadButton 统一限制与提示；生产同源反代；需要更大/更多类型时再提后端调整 |
| 响应形态风险 | 成功 raw data、失败 `{error}`、删除 204 无 body | request 适配层统一处理三种形态，业务层不再关心 |
| 范围蔓延风险 | 后端改造欲望膨胀 | 严格遵守第七节最小改动清单，超出项一律进 T6-2 backlog |

> 本轮只输出规划。确认本计划（尤其 Q1~Q8 与 B1~B5 范围）后，即可从 T0-2/T1-1 开始按编号执行。
