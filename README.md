# Mockman - API Mock Server

Mockman เป็น Mock API Server ที่เขียนด้วยภาษา Go สำหรับจำลองการตอบสนองของ API อย่างรวดเร็วและง่ายดาย

## โครงสร้างโปรเจค

```
mockman/
├── main.go                    # Entry point ของแอปพลิเคชัน
├── go.mod                     # Go module dependencies
├── go.sum                     # Dependency checksums
├── README.md                  # เอกสารนี้
├── config/
│   └── mocks/
│       └── users.yaml         # Mock configurations
└── internal/                  # Internal packages
    ├── models/                # Data models
    │   └── mock.go
    ├── config/                # Configuration loading
    │   └── loader.go
    ├── matcher/               # Request matching logic
    │   └── matcher.go
    ├── handler/               # HTTP request handling
    │   └── handler.go
    ├── logger/                # Logging configuration
    │   └── logger.go
    └── server/                # Server setup and management
        └── server.go
```

## การติดตั้งและรัน

### 1. ติดตั้ง Dependencies
```bash
go mod tidy
```

### 2. รันแอปพลิเคชัน
```bash
go run main.go
```

### 3. รันด้วย Configuration กำหนดเอง
```bash
export PORT=3000
export MOCK_CONFIG_PATH=./config/mocks
export LOG_LEVEL=DEBUG
export ENABLE_VERSIONING=true
export ENABLE_PROXY=true
export PROXY_RULES_PATH=config/proxy-rules.yaml
go run main.go
```

## การใช้งานกับ Docker

### 1. Build Docker Image
```bash
make build
# หรือ
docker build -t mockman:latest .
```

### 2. รัน Container พื้นฐาน
```bash
make run
# หรือ
docker-compose up -d mockman
```

### 3. รัน Container พร้อม Versioning
```bash
make run-versioned
# หรือ
docker-compose --profile versioned up -d mockman-versioned
```

### 4. รัน Container พร้อม Proxy
```bash
make run-proxy
# หรือ
docker-compose --profile proxy up -d mockman-proxy
```

### 5. ทดสอบ API Endpoints
```bash
# ทดสอบ health check
curl http://localhost:8080/health

# ทดสอบ mock endpoints
curl http://localhost:8080/auth/login

# ทดสอบ versioned endpoints
curl http://localhost:8081/v1/auth/login
curl http://localhost:8081/v2/auth/login

# ทดสอบ proxy endpoints
curl http://localhost:8082/external/posts/1
```

### 6. ดู Logs
```bash
make logs
# หรือ
docker-compose logs -f
```

### 7. หยุด Containers
```bash
make stop
# หรือ
docker-compose down
```
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Port ที่เซิร์ฟเวอร์จะรัน |
| `MOCK_CONFIG_PATH` | `config/mocks` | Path ไปยังโฟลเดอร์ที่เก็บ mock configurations |
| `LOG_LEVEL` | `INFO` | Log level (DEBUG, INFO, WARN, ERROR) |
| `ENABLE_VERSIONING` | `false` | เปิดใช้งาน API versioning (true/false) |
| `ENABLE_PROXY` | `false` | เปิดใช้งาน proxy forwarding (true/false) |
| `PROXY_RULES_PATH` | `config/proxy-rules.yaml` | Path ไปยังไฟล์ proxy rules configuration |

## การกำหนด Mock Configuration

สร้างไฟล์ YAML ในโฟลเดอร์ `config/mocks/` โดยชื่อไฟล์จะเป็น prefix ของ path:

### ตัวอย่างไฟล์ `config/mocks/auth.yaml`:
```yaml
auth:
  - request:
      method: GET
      path: /login          # จะกลายเป็น /auth/login
    response:
      status: 200
      headers:
        Content-Type: application/json
      body:
        message: "Login page"

  - request:
      method: POST
      path: /login          # จะกลายเป็น /auth/login
      body:
        username: admin
        password: secret
    response:
      status: 200
      headers:
        Content-Type: application/json
      body:
        token: "abc123"
      response_time: 1000   # 1 second delay
```

### ตัวอย่างไฟล์ `config/mocks/users.yaml`:
```yaml
users:
  - request:
      method: GET
      path: /list           # จะกลายเป็น /users/list
    response:
      status: 200
      headers:
        Content-Type: application/json
      body:
        users:
          - id: 1
            name: "John Doe"
            email: "john@example.com"
      response_time: 2000   # 2 seconds delay

  - request:
      method: POST
      path: /create         # จะกลายเป็น /users/create
      headers:
        Content-Type: application/json
      body:
        name: "New User"
        email: "newuser@example.com"
    response:
      status: 201
      headers:
        Content-Type: application/json
      body:
        id: 3
        name: "New User"
        email: "newuser@example.com"
      response_time: 500    # 500ms delay
```

### กฎการตั้งชื่อไฟล์:
- ไฟล์ `auth.yaml` → prefix `/auth`
- ไฟล์ `users.yaml` → prefix `/users`
- ไฟล์ `products.yaml` → prefix `/products`
- ไฟล์ `orders.yaml` → prefix `/orders`

### API Versioning (เมื่อเปิด ENABLE_VERSIONING=true):

โครงสร้างโฟลเดอร์สำหรับ versioning:
```
config/mocks/
├── v1/
│   ├── auth.yaml          # → /v1/auth/login
│   └── users.yaml         # → /v1/users/list
└── v2/
    ├── auth.yaml          # → /v2/auth/login
    └── users.yaml         # → /v2/users/list
```

กฎการตั้งชื่อสำหรับ versioning:
- โฟลเดอร์ `v1/` → prefix `/v1`
- โฟลเดอร์ `v2/` → prefix `/v2`
- ไฟล์ `v1/auth.yaml` → prefix `/v1/auth`
- ไฟล์ `v2/users.yaml` → prefix `/v2/users`

## การกำหนด Proxy Rules

สร้างไฟล์ `config/proxy-rules.yaml` เพื่อกำหนด proxy rules:

```yaml
proxy_rules:
  # Proxy all /api/* requests to backend API
  - path: "/api/*"
    target_url: "https://api.example.com"
    timeout: 30
    headers:
      X-API-Key: "your-api-key"
      X-Source: "mockman-proxy"

  # Proxy all /external/* requests to external service
  - path: "/external/*"
    target_url: "https://jsonplaceholder.typicode.com"
    timeout: 10
    headers:
      X-Source: "mockman-proxy"

  # Proxy specific endpoint to different backend
  - path: "/auth/real"
    target_url: "https://auth-service.example.com"
    timeout: 15
    headers:
      X-Service: "auth"
      X-Source: "mockman-proxy"
```

### รูปแบบ Path Patterns:
- `"/api/*"` - Wildcard pattern (proxy ทุก path ที่ขึ้นต้นด้วย /api/)
- `"/users/:id"` - Parameter pattern (proxy /users/1, /users/2, etc.)
- `"/auth/real"` - Exact match (proxy เฉพาะ /auth/real เท่านั้น)

## ฟีเจอร์

### 1. Request Matching
- **HTTP Method**: GET, POST, PUT, DELETE, etc.
- **Path**: รองรับ path parameters เช่น `/users/:id`
- **Headers**: จับคู่ตาม HTTP headers
- **Query Parameters**: จับคู่ตาม URL query parameters
- **Request Body**: จับคู่ตาม JSON body

### 2. Response Configuration
- **Status Code**: กำหนด HTTP status code
- **Headers**: กำหนด response headers
- **Body**: กำหนด response body (JSON)
- **Response Time**: กำหนด response time delay (milliseconds)

### 3. Proxy Functionality
- **Path-Specific Proxy**: กำหนด proxy rules สำหรับ path เฉพาะ
- **Pattern Matching**: รองรับ wildcard patterns (`/api/*`) และ parameters (`/users/:id`)
- **Multiple Backends**: ใช้ backend หลายตัวตาม path ที่กำหนด
- **Header Customization**: กำหนด custom headers สำหรับแต่ละ proxy rule
- **Timeout Configuration**: กำหนด timeout สำหรับแต่ละ proxy rule

### 4. Logging
- **Structured Logging**: ใช้ slog สำหรับ structured logging
- **Configurable Levels**: ปรับ log level ได้
- **Request Tracking**: แสดงข้อมูล request และ response time

## การใช้งาน

### 1. Standard Mode (ไม่มี Versioning)
```bash
# GET /auth/login
curl http://localhost:8080/auth/login

# POST /auth/login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "secret"}'

# GET /users/list
curl http://localhost:8080/users/list
```

### 2. Versioning Mode (เปิด ENABLE_VERSIONING=true)
```bash
# Version 1 (with response time delays)
curl http://localhost:8080/v1/auth/login
curl -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "secret"}'  # 1 second delay
curl http://localhost:8080/v1/users/list            # 2 seconds delay

# Version 2 (with response time delays)
curl http://localhost:8080/v2/auth/login
curl -X POST http://localhost:8080/v2/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "secret"}'  # 500ms delay
curl http://localhost:8080/v2/users/list
```

### 3. ทดสอบ Response Time
```bash
# ทดสอบ response time ด้วย time command
time curl -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "secret"}'

# ผลลัพธ์: real    0m1.005s (ประมาณ 1 วินาที)
```

### 4. ทดสอบ Proxy Functionality
```bash
# เปิดใช้งาน proxy
export ENABLE_PROXY=true
export PROXY_RULES_PATH=config/proxy-rules.yaml

# ทดสอบ proxy rules ต่างๆ
curl http://localhost:8080/api/users          # → https://api.example.com/api/users
curl http://localhost:8080/external/posts/1   # → https://jsonplaceholder.typicode.com/external/posts/1
curl http://localhost:8080/auth/real          # → https://auth-service.example.com/auth/real

# ทดสอบ request ที่มี mock (จะใช้ mock response)
curl http://localhost:8080/v1/auth/login
```

### 3. ดู Logs
```bash
# ตั้งค่า log level เป็น DEBUG เพื่อดูรายละเอียด
export LOG_LEVEL=DEBUG
go run main.go
```

## การพัฒนา

### เพิ่ม Mock Configuration ใหม่
1. สร้างไฟล์ YAML ใหม่ใน `config/mocks/`
2. กำหนด request และ response ตามต้องการ
3. รีสตาร์ทเซิร์ฟเวอร์

### ปรับปรุง Request Matching
แก้ไขไฟล์ `internal/matcher/matcher.go` เพื่อเพิ่ม logic การจับคู่ใหม่

### เพิ่ม Response Types ใหม่
แก้ไขไฟล์ `internal/models/mock.go` เพื่อเพิ่ม response types ใหม่

## ข้อดีของโครงสร้างใหม่

1. **Separation of Concerns**: แยกความรับผิดชอบเป็น packages ต่างๆ
2. **Testability**: แต่ละ package สามารถทดสอบแยกกันได้
3. **Maintainability**: โค้ดอ่านง่ายและปรับปรุงง่าย
4. **Scalability**: สามารถเพิ่มฟีเจอร์ใหม่ได้ง่าย
5. **Configuration**: รองรับการกำหนดค่าผ่าน environment variables 