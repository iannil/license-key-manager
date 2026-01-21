# CLAUDE.md

本文件为 Claude Code (claude.ai/code) 在此仓库中工作时提供指导。

## 项目概述

面向独立开发者的"设置即遗忘"软件授权管理微服务。设计目标是在最小化 VPS 资源上运行（<50MB 内存，<20MB Docker 镜像），实现零维护。

**当前状态：** V1.0 开发完成，待发布。

## 技术栈

- **语言：** Go 1.22+
- **Web 框架：** Fiber v2
- **数据库：** SQLite + GORM
- **部署：** Docker (Alpine)

## 项目结构

```
license-key-manager/
├── cmd/server/main.go           # 应用入口
├── internal/
│   ├── config/config.go         # 配置管理
│   ├── database/db.go           # 数据库层
│   ├── models/                   # 数据模型
│   │   ├── license.go
│   │   └── activation.go
│   ├── services/                 # 业务逻辑
│   │   ├── keygen.go            # 授权码生成
│   │   └── license.go           # 授权服务
│   ├── handlers/                 # HTTP 处理器
│   │   ├── license.go           # 公开 API
│   │   ├── admin.go             # 管理 API
│   │   └── webhook.go           # Webhook
│   └── middleware/               # 中间件
│       ├── auth.go              # Admin 认证
│       └── webhook.go           # Webhook 验证
├── pkg/response/response.go      # 统一响应格式
└── docs/                         # 文档
```

## 常用命令

```bash
# 开发
go run ./cmd/server              # 启动服务
go test -v ./...                 # 运行测试
go test -cover ./...             # 测试覆盖率

# 构建
go build -o bin/license-manager ./cmd/server

# Docker
docker-compose up -d             # 启动容器
docker-compose logs -f           # 查看日志
docker-compose down              # 停止容器
```

## API 接口

**公开接口（无需认证）：**
- `POST /v1/licenses/activate` - 激活授权
- `POST /v1/licenses/validate` - 验证授权
- `POST /v1/licenses/deactivate` - 解除激活

**管理接口（需 X-Admin-Secret 请求头）：**
- `POST /admin/licenses` - 创建授权码
- `GET /admin/licenses/:key` - 查询授权详情
- `PUT /admin/licenses/:key/revoke` - 吊销授权码

**Webhook（签名验证）：**
- `POST /webhooks/lemonsqueezy`
- `POST /webhooks/gumroad`

**健康检查：**
- `GET /health`

## 配置（环境变量）

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `PORT` | 服务端口 | 8080 |
| `DB_TYPE` | 数据库类型 | sqlite |
| `DB_PATH` | 数据库路径 | ./data/licenses.db |
| `ADMIN_SECRET` | 管理 API 密钥 | - |
| `LEMONSQUEEZY_SECRET` | LemonSqueezy Webhook 密钥 | - |
| `GUMROAD_PRODUCT_PERMALINK` | Gumroad 产品标识 | - |

## 核心实体

**License：** Key, ProductID, UserEmail, OrderID, Platform, MaxActivations, ActivatedCount, Status, ExpirationDate

**Activation：** LicenseID, MachineID, DeviceName, IP, LastCheckIn

## 授权码格式

`PREFIX-XXXX-XXXX-XXXX-XXXX`（例如：`PRO-A1B2-C3D4-E5F6-G7H8`）

## 测试

```bash
# 运行所有测试
go test -v ./...

# 运行特定包测试
go test -v ./internal/services/...

# 基准测试
go test -bench=. ./internal/services/...
```
