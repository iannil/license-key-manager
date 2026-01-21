# License Key Manager

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

面向独立开发者的"设置即遗忘"软件授权管理微服务。

[English](./README.md)

## 特性

- **极低资源占用** - Go + SQLite，<50MB 内存，<20MB Docker 镜像
- **零维护** - 自动处理支付平台 Webhook，自动发码、退款自动吊销
- **数据私有** - 数据完全掌控在自己的服务器上
- **支付闭环** - 直接对接 Gumroad / LemonSqueezy

## 快速开始

### 使用 Docker（推荐）

```bash
# 克隆仓库
git clone https://github.com/zrs-products/license-key-manager.git
cd license-key-manager

# 配置环境变量
cp .env.example .env
# 编辑 .env 文件，设置 ADMIN_SECRET

# 使用 Docker Compose 启动
docker-compose up -d
```

### 从源码构建

```bash
# 前提：Go 1.22+
go build -o license-manager ./cmd/server

# 运行
./license-manager
```

### 验证安装

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

## 配置项

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `PORT` | 服务端口 | `8080` |
| `DB_TYPE` | 数据库类型 | `sqlite` |
| `DB_PATH` | SQLite 数据库路径 | `./data/licenses.db` |
| `ADMIN_SECRET` | 管理 API 密钥 | （必填） |
| `LEMONSQUEEZY_SECRET` | LemonSqueezy Webhook 签名密钥 | - |
| `GUMROAD_PRODUCT_PERMALINK` | Gumroad 产品标识，用于验证 | - |

## API 文档

### 公开接口（无需认证）

#### 激活授权

```http
POST /v1/licenses/activate
Content-Type: application/json

{
  "key": "PRO-XXXX-XXXX-XXXX-XXXX",
  "machine_id": "设备唯一标识",
  "device_name": "MacBook Pro"
}
```

**响应：**
```json
{
  "success": true,
  "data": {
    "valid": true,
    "license_id": 1,
    "product_id": "my-app",
    "is_new_activation": true
  }
}
```

#### 验证授权

```http
POST /v1/licenses/validate
Content-Type: application/json

{
  "key": "PRO-XXXX-XXXX-XXXX-XXXX",
  "machine_id": "设备唯一标识"
}
```

#### 解绑设备

```http
POST /v1/licenses/deactivate
Content-Type: application/json

{
  "key": "PRO-XXXX-XXXX-XXXX-XXXX",
  "machine_id": "设备唯一标识"
}
```

### 管理接口（需要 `X-Admin-Secret` 请求头）

#### 创建授权码

```http
POST /admin/licenses
X-Admin-Secret: your-admin-secret
Content-Type: application/json

{
  "product_id": "my-app",
  "user_email": "customer@example.com",
  "max_activations": 3,
  "expiration_days": 365,
  "prefix": "PRO"
}
```

#### 查询授权详情

```http
GET /admin/licenses/:key
X-Admin-Secret: your-admin-secret
```

#### 吊销授权

```http
PUT /admin/licenses/:key/revoke
X-Admin-Secret: your-admin-secret
```

### Webhook 接口

#### LemonSqueezy

```http
POST /webhooks/lemonsqueezy
```

支持的事件：
- `order_created` - 创建新授权码
- `order_refunded` - 吊销授权码
- `subscription_cancelled` - 吊销授权码

#### Gumroad

```http
POST /webhooks/gumroad
```

自动处理销售和退款事件。

## 客户端集成示例

### Node.js / Electron

```javascript
const crypto = require('crypto');
const axios = require('axios');
const os = require('os');

const LICENSE_SERVER = 'https://license.yourdomain.com';

// 生成设备唯一标识
function getMachineId() {
  const { networkInterfaces, cpus, hostname } = require('os');
  const data = JSON.stringify({
    hostname: hostname(),
    cpus: cpus()[0]?.model,
    network: Object.values(networkInterfaces()).flat().find(i => !i.internal)?.mac
  });
  return crypto.createHash('sha256').update(data).digest('hex').substring(0, 32);
}

async function activateLicense(licenseKey) {
  try {
    const response = await axios.post(`${LICENSE_SERVER}/v1/licenses/activate`, {
      key: licenseKey,
      machine_id: getMachineId(),
      device_name: os.hostname()
    });
    return response.data.success;
  } catch (error) {
    if (error.response?.data?.error?.code === 'MACHINE_LIMIT_EXCEEDED') {
      console.error('激活设备数已达上限');
    }
    return false;
  }
}

async function validateLicense(licenseKey) {
  try {
    const response = await axios.post(`${LICENSE_SERVER}/v1/licenses/validate`, {
      key: licenseKey,
      machine_id: getMachineId()
    });
    return response.data.success;
  } catch (error) {
    return false;
  }
}
```

### Python

```python
import hashlib
import platform
import requests

LICENSE_SERVER = 'https://license.yourdomain.com'

def get_machine_id():
    data = f"{platform.node()}-{platform.processor()}-{platform.system()}"
    return hashlib.sha256(data.encode()).hexdigest()[:32]

def activate_license(license_key):
    try:
        response = requests.post(f"{LICENSE_SERVER}/v1/licenses/activate", json={
            "key": license_key,
            "machine_id": get_machine_id(),
            "device_name": platform.node()
        })
        return response.json().get("success", False)
    except:
        return False

def validate_license(license_key):
    try:
        response = requests.post(f"{LICENSE_SERVER}/v1/licenses/validate", json={
            "key": license_key,
            "machine_id": get_machine_id()
        })
        return response.json().get("success", False)
    except:
        return False
```

## 错误码

| 错误码 | 说明 |
|--------|------|
| `LICENSE_NOT_FOUND` | 授权码不存在 |
| `LICENSE_INVALID` | 授权码无效或已过期 |
| `LICENSE_REVOKED` | 授权码已被吊销 |
| `MACHINE_LIMIT_EXCEEDED` | 设备激活数已达上限 |
| `MACHINE_NOT_FOUND` | 该设备未激活此授权 |
| `UNAUTHORIZED` | 管理密钥无效 |
| `INVALID_SIGNATURE` | Webhook 签名验证失败 |

## 项目结构

```
license-key-manager/
├── cmd/server/main.go          # 应用入口
├── internal/
│   ├── config/                 # 配置管理
│   ├── database/               # 数据库层
│   ├── models/                 # 数据模型 (License, Activation)
│   ├── services/               # 业务逻辑
│   ├── handlers/               # HTTP 处理器
│   └── middleware/             # 认证 & Webhook 签名验证
├── pkg/response/               # 统一响应格式
├── Dockerfile
├── docker-compose.yml
└── docs/
```

## 开发

```bash
# 运行测试
go test -v ./...

# 测试覆盖率
go test -cover ./...

# 构建
go build -o bin/license-manager ./cmd/server
```

## 路线图

### V1.0（已完成）

- [x] 授权码生成与管理
- [x] 授权激活 / 验证 / 解绑 API
- [x] 管理 API（创建 / 查询 / 吊销授权码）
- [x] Gumroad Webhook 集成
- [x] LemonSqueezy Webhook 集成
- [x] SQLite 数据库支持
- [x] Docker 部署支持
- [x] 单元测试

### 未来计划

- [ ] Go-Cache 缓存层（高频验证请求优化）
- [ ] 离线验证（RSA 签名许可文件）
- [ ] 浮动授权（基于心跳）
- [ ] PostgreSQL/MySQL 支持
- [ ] 邮件通知集成

## 贡献

欢迎贡献代码！请随时提交 Pull Request。

## 开源协议

本项目基于 MIT 协议开源 - 详见 [LICENSE](LICENSE) 文件。
