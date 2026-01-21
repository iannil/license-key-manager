# 技术规格设计文档

> 状态：✅ 已完成
> 版本：v1.0
> 最后更新：2025-01-21

---

这份技术方案旨在构建一个**"开箱即用、零维护、逻辑闭环"**的软件授权微服务。

**设计哲学：** **Set & Forget (设置即遗忘)**。
独立开发者不需要一个复杂的管理后台（Admin Panel），他们需要的是一个跑在几美元VPS上的Docker容器，能自动处理支付平台的Webhook，并提供一个极其简单的API给客户端验证。

---

## 1. 技术栈选型 (Tech Stack)

* **运行时**: **Go (Golang)** - 编译即部署，内存占用极低（<50MB），并发性能极强，非常适合做鉴权网关。
* **Web框架**: **Fiber** 或 **Gin** - 轻量级，高性能路由。
* **数据库**: **SQLite** (默认) - 对于单体授权服务，SQLite足够支撑数万并发，且无需额外部署数据库容器，数据就是一个 `.db` 文件，备份极其简单。提供 **PostgreSQL/MySQL** 驱动供高阶用户切换。
* **缓存**: **Go-Cache** (内存缓存) - 缓存高频的验证请求，减少数据库IO。
* **部署**: **Docker (Distroless)** - 最终镜像大小控制在 20MB 以内。

---

## 2. 核心业务逻辑设计

### 2.1 密钥格式 (License Key Format)

不使用简单的 UUID，采用具有一定自校验能力的格式，提升专业感和防伪性。

* **格式**: `PREFIX-XXXX-XXXX-XXXX-XXXX`
* **示例**: `PRO-A1B2-C3D4-E5F6-G7H8`
* **生成算法**: 加密随机数生成 + Luhn算法或类似的校验位（可选，防止手输错误）。

### 2.2 核心实体模型 (Entity Model)

```go
type License struct {
    ID             uint      `gorm:"primaryKey"`
    Key            string    `gorm:"uniqueIndex"` // 授权码
    ProductID      string    // 产品标识 (如 "my-app-v1")
    UserEmail      string    // 购买者邮箱
    OrderID        string    // 支付平台的订单号 (Gumroad/LemonSqueezy ID)
    Platform       string    // 来源平台 (gumroad, lemonsqueezy, manual)
    MaxActivations int       // 最大激活设备数 (默认 1)
    ActivatedCount int       // 当前已激活数
    Status         string    // active, revoked, expired
    ExpirationDate *time.Time // 过期时间 (可选，用于订阅制)
    CreatedAt      time.Time
    UpdatedAt      time.Time
}

type Activation struct {
    ID          uint   `gorm:"primaryKey"`
    LicenseID   uint   `gorm:"index"`
    MachineID   string // 客户端设备指纹 (Fingerprint)
    DeviceName  string // 设备名称 (如 "MacBook Pro")
    IP          string // 激活时的IP
    LastCheckIn time.Time // 最后一次心跳验证时间
}
```

---

## 3. API 接口设计 (RESTful)

为了极致简化，API 均通过 Header 进行简单的 Admin Secret 保护（管理端），或无需认证（验证端）。

### 3.1 客户端使用 (Public APIs)

* **验证并激活 (Verify & Activate)**
  * `POST /v1/licenses/activate`
  * **Body**: `{ "key": "PRO-XXX", "machine_id": "hw-123", "device_name": "My PC" }`
  * **逻辑**:
    1. 检查 Key 是否存在且状态为 `active`。
    2. 检查是否过期。
    3. 检查该 `machine_id` 是否已在 `Activation` 表中 -> 是：更新 `LastCheckIn`，返回成功。
    4. 否 -> 检查 `ActivatedCount < MaxActivations` -> 是：插入新激活记录，Count+1，返回成功。
    5. 否 -> 返回错误 `MACHINE_LIMIT_EXCEEDED`。

* **仅验证 (Validate / Check-in)**
  * `POST /v1/licenses/validate`
  * **Body**: `{ "key": "PRO-XXX", "machine_id": "hw-123" }`
  * **逻辑**: 轻量级检查，用于软件启动时的静默验证。如果 `machine_id` 不匹配或 Key 被吊销，返回无效。

* **解绑/停用 (Deactivate)**
  * `POST /v1/licenses/deactivate`
  * **Body**: `{ "key": "PRO-XXX", "machine_id": "hw-123" }`
  * **逻辑**: 删除对应的激活记录，ActivatedCount-1。

### 3.2 管理端/Webhook (Admin APIs)

* **Webhook 接收器 (Webhook Handler)**
  * `POST /webhooks/lemonsqueezy`
  * `POST /webhooks/gumroad`
  * **逻辑**:
    1. 验证签名 (Signature Verification)，确保请求来自官方。
    2. 解析 Payload，提取 `user_email`, `order_id`, `product_id`。
    3. 事件类型 `order_created` -> 生成新 Key -> 存入数据库 -> **(可选) 调用邮件服务发送 Key 给用户** (如果支付平台本身不支持自定义发码)。
    4. 事件类型 `subscription_cancelled` -> 标记 Key 为 `expired` 或 `revoked`。

* **手动管理**
  * `POST /admin/licenses` (生成 Key)
  * `PUT /admin/licenses/{key}/revoke` (吊销)

---

## 4. 部署与配置设计

为了让小白开发者也能用，我们只提供**一种**部署方式：`docker-compose`。

**docker-compose.yml**

```yaml
version: '3.8'
services:
  license-manager:
    image: ghcr.io/your-repo/license-manager:latest
    container_name: license_manager
    restart: always
    ports:
      - "8080:8080"
    volumes:
      - ./data:/app/data  # SQLite 数据文件挂载
    environment:
      - ADMIN_SECRET=changeme_strongly  # 管理API的密钥
      - DB_TYPE=sqlite                  # 或 postgres
      - LEMONSQUEEZY_SECRET=...         # Webhook 签名密钥
      - GUMROAD_PRODUCT_PERMALINK=...   # 用于匹配产品
```

---

## 5. 客户端集成示例 (SDK 理念)

虽然服务端是核心，但为了解决"痛点"，我们必须提供 Copy-Paste 级别的客户端代码示例。

**Electron / Node.js 示例代码:**

```javascript
const machineId = require('node-machine-id');
const axios = require('axios');

async function activateLicense(key) {
  const mid = await machineId.machineId(); // 获取设备指纹
  try {
    const res = await axios.post('https://api.your-domain.com/v1/licenses/activate', {
      key: key,
      machine_id: mid,
      device_name: os.hostname()
    });
    // 保存 res.data.token 或签名到本地存储
    return true;
  } catch (error) {
    if (error.response.status === 403) {
      alert("激活设备数已达上限！");
    }
    return false;
  }
}
```

---

## 6. 进阶特性 (V2 规划)

1. **离线验证 (Offline Validation)**:
   * 服务端使用 RSA 私钥对"许可文件"进行签名。
   * 客户端内置公钥，验证签名有效性。
   * 适用于内网环境或不想频繁联网验证的软件。
2. **浮动授权 (Floating License)**:
   * 允许 Key 同时激活 N 台设备，但必须保持在线心跳，超时自动释放占位。

---

## 7. 总结：为什么这个方案能赢？

1. **极低资源占用**: Go + SQLite，在 1核512MB 的 $5 VPS 上能跑得飞快，完全不占用开发者宝贵的服务器资源。
2. **数据隐私**: 相比于使用第三方授权服务（如 Keygen.sh，收费且数据在别人家），这个方案数据完全私有。
3. **支付闭环**: 直接打通 Gumroad/LemonSqueezy，开发者躺着收钱，系统自动发码、自动封号（退款时）。

这个设计直击独立开发者的软肋，技术实现难度适中（P1级），是一个非常完美的开源项目选题。
