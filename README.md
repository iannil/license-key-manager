# License Key Manager

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A "set-and-forget" software license management microservice for indie developers.

[中文文档](./README_CN.md)

## Features

- **Ultra-lightweight** - Go + SQLite, <50MB memory, <20MB Docker image
- **Zero maintenance** - Auto-handles payment platform webhooks, auto-generates keys, auto-revokes on refund
- **Data privacy** - Your data stays on your server
- **Payment integration** - Direct integration with Gumroad & LemonSqueezy

## Quick Start

### Using Docker (Recommended)

```bash
# Clone the repository
git clone https://github.com/zrs-products/license-key-manager.git
cd license-key-manager

# Configure environment variables
cp .env.example .env
# Edit .env and set ADMIN_SECRET

# Start with Docker Compose
docker-compose up -d
```

### Build from Source

```bash
# Prerequisites: Go 1.22+
go build -o license-manager ./cmd/server

# Run
./license-manager
```

### Verify Installation

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

## Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `DB_TYPE` | Database type | `sqlite` |
| `DB_PATH` | SQLite database path | `./data/licenses.db` |
| `ADMIN_SECRET` | Admin API secret key | (required) |
| `LEMONSQUEEZY_SECRET` | LemonSqueezy webhook signing secret | - |
| `GUMROAD_PRODUCT_PERMALINK` | Gumroad product permalink for verification | - |

## API Reference

### Public APIs (No Authentication)

#### Activate License

```http
POST /v1/licenses/activate
Content-Type: application/json

{
  "key": "PRO-XXXX-XXXX-XXXX-XXXX",
  "machine_id": "unique-device-fingerprint",
  "device_name": "MacBook Pro"
}
```

**Response:**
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

#### Validate License

```http
POST /v1/licenses/validate
Content-Type: application/json

{
  "key": "PRO-XXXX-XXXX-XXXX-XXXX",
  "machine_id": "unique-device-fingerprint"
}
```

#### Deactivate License

```http
POST /v1/licenses/deactivate
Content-Type: application/json

{
  "key": "PRO-XXXX-XXXX-XXXX-XXXX",
  "machine_id": "unique-device-fingerprint"
}
```

### Admin APIs (Requires `X-Admin-Secret` Header)

#### Create License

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

#### Get License Details

```http
GET /admin/licenses/:key
X-Admin-Secret: your-admin-secret
```

#### Revoke License

```http
PUT /admin/licenses/:key/revoke
X-Admin-Secret: your-admin-secret
```

### Webhooks

#### LemonSqueezy

```http
POST /webhooks/lemonsqueezy
```

Supported events:
- `order_created` - Creates a new license
- `order_refunded` - Revokes the license
- `subscription_cancelled` - Revokes the license

#### Gumroad

```http
POST /webhooks/gumroad
```

Handles sale and refund events automatically.

## Client Integration

### Node.js / Electron

```javascript
const crypto = require('crypto');
const axios = require('axios');
const os = require('os');

const LICENSE_SERVER = 'https://license.yourdomain.com';

// Generate a unique machine ID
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
      console.error('Activation limit reached');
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

## Error Codes

| Code | Description |
|------|-------------|
| `LICENSE_NOT_FOUND` | License key does not exist |
| `LICENSE_INVALID` | License is invalid or expired |
| `LICENSE_REVOKED` | License has been revoked |
| `MACHINE_LIMIT_EXCEEDED` | Device activation limit reached |
| `MACHINE_NOT_FOUND` | Device not activated for this license |
| `UNAUTHORIZED` | Invalid admin secret |
| `INVALID_SIGNATURE` | Webhook signature verification failed |

## Project Structure

```
license-key-manager/
├── cmd/server/main.go          # Application entry point
├── internal/
│   ├── config/                 # Configuration management
│   ├── database/               # Database layer
│   ├── models/                 # Data models (License, Activation)
│   ├── services/               # Business logic
│   ├── handlers/               # HTTP handlers
│   └── middleware/             # Auth & webhook verification
├── pkg/response/               # Unified response format
├── Dockerfile
├── docker-compose.yml
└── docs/
```

## Development

```bash
# Run tests
go test -v ./...

# Run with coverage
go test -cover ./...

# Build
go build -o bin/license-manager ./cmd/server
```

## Roadmap

### V1.0 (Completed)

- [x] License key generation and management
- [x] License activation / validation / deactivation APIs
- [x] Admin APIs (create / query / revoke licenses)
- [x] Gumroad webhook integration
- [x] LemonSqueezy webhook integration
- [x] SQLite database support
- [x] Docker deployment support
- [x] Unit tests

### Future Plans

- [ ] Go-Cache for high-frequency validation caching
- [ ] Offline validation (RSA-signed license files)
- [ ] Floating licenses (heartbeat-based)
- [ ] PostgreSQL/MySQL support
- [ ] Email notification integration

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
