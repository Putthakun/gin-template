# Gin Template — Clean Architecture

> Template สำหรับสร้าง REST API ด้วย **Go + Gin** ตามหลัก **Clean Architecture**
> ออกแบบให้เป็น Best Practices reference ที่สามารถ clone แล้วนำไปต่อยอดได้ทันที

---

## สารบัญ

- [ภาพรวม Architecture](#ภาพรวม-architecture)
- [โครงสร้างโฟลเดอร์](#โครงสร้างโฟลเดอร์)
- [แต่ละ Layer คืออะไร และต้อง implement อะไรที่ไหน](#แต่ละ-layer-คืออะไร-และต้อง-implement-อะไรที่ไหน)
- [Flow ของ Request](#flow-ของ-request)
- [กฎที่ต้องรู้ (Dependency Rule)](#กฎที่ต้องรู้-dependency-rule)
- [วิธีเพิ่ม Feature ใหม่](#วิธีเพิ่ม-feature-ใหม่)
- [Tech Stack](#tech-stack)
- [การติดตั้งและรัน](#การติดตั้งและรัน)
- [API Endpoints](#api-endpoints)
- [Best Practices ที่ใช้ใน Template นี้](#best-practices-ที่ใช้ใน-template-นี้)
- [การ Deploy ด้วย Docker](#การ-deploy-ด้วย-docker)

---

## ภาพรวม Architecture

Template นี้ใช้ **Clean Architecture** (บางคนเรียก Onion Architecture หรือ Hexagonal Architecture)
แก่นกลางของแนวคิดคือ: **Business Logic ต้องไม่รู้จัก Framework หรือ Database**

```
┌──────────────────────────────────────────────────────────┐
│                  Delivery Layer (HTTP)                   │
│          Gin Handlers · Middleware · Router              │
│    Parse Request -> Call UseCase -> Write Response       │
├──────────────────────────────────────────────────────────┤
│                    Use Case Layer                        │
│              Application Business Rules                  │
│    Knows only Domain interfaces, no DB/Framework         │
├──────────────────────────────────────────────────────────┤
│                   Domain Layer (Core)                    │
│             Entity + Repository Interfaces               │
│    No imports — all other layers depend on this          │
├────────────────────────────┬─────────────────────────────┤
│      Repository Layer      │    Infrastructure Layer     │
│   GORM implementations     │   DB connection · Config    │
│   maps Entity <-> DB Model │   no business logic         │
└────────────────────────────┴─────────────────────────────┘
```

> **อ่านแผนภาพ:** แต่ละกรอบคือ 1 Layer — Delivery (รับ HTTP) → Use Case (Logic หลัก) → Domain (Core ของทุกอย่าง) → Repository/Infrastructure (ติดต่อ DB)

---

## โครงสร้างโฟลเดอร์

```
gin-template/
│
├── cmd/
│   └── server/
│       └── main.go                  ← Entry point, ต่อสาย DI ทุกอย่างที่นี่
│
├── internal/                        ← ห้าม import จากภายนอก project
│   │
│   ├── domain/                      ← Layer ในสุด (Core)
│   │   ├── entity/
│   │   │   └── user.go              ← Domain Model บริสุทธิ์ ไม่มี GORM/Gin
│   │   └── repository/
│   │       └── user_repository.go   ← Interface ของ Repository (สัญญา)
│   │
│   ├── usecase/                     ← Application Business Rules
│   │   └── user/
│   │       ├── dto.go               ← Input/Output DTO (request/response structs)
│   │       ├── user_usecase.go      ← Interface ของ Use Case
│   │       ├── user_usecase_impl.go ← Logic จริงอยู่ที่นี่
│   │       └── user_usecase_test.go ← Unit test (mock repository)
│   │
│   ├── repository/                  ← Concrete implementation (GORM + Postgres)
│   │   └── postgres/
│   │       ├── model/
│   │       │   └── user_model.go    ← GORM Model (มี tags, soft delete)
│   │       └── user_repository.go   ← แปลง Entity ↔ GORM Model + query DB
│   │
│   ├── infrastructure/              ← ติดต่อ external systems
│   │   └── database/
│   │       └── postgres.go          ← เปิด connection, pool, AutoMigrate
│   │
│   └── delivery/                    ← HTTP layer (Interface Adapter)
│       └── http/
│           ├── handler/
│           │   └── user_handler.go  ← Parse request, call use case, write response
│           ├── middleware/
│           │   ├── auth.go          ← JWT validation + RBAC
│           │   ├── cors.go          ← CORS headers
│           │   ├── logger.go        ← Request logging (zap)
│           │   └── request_id.go   ← Inject X-Request-ID
│           └── router/
│               └── router.go        ← Route ทั้งหมดอยู่ที่นี่
│
├── pkg/                             ← Shared utilities (ใช้ได้ทั่ว project)
│   ├── apperror/
│   │   └── error.go                 ← Custom error types พร้อม HTTP status code
│   ├── config/
│   │   └── config.go                ← อ่าน env vars → Config struct
│   ├── logger/
│   │   └── logger.go                ← Global logger (uber/zap)
│   └── response/
│       └── response.go              ← Standard JSON response envelope
│
├── database/
│   └── migrations/
│       └── 001_create_users_table.sql ← SQL reference schema
│
├── .env.example                     ← Copy → .env แล้วแก้ค่า
├── .gitignore
├── docker-compose.yml               ← Postgres + App containers
├── Dockerfile                       ← Multi-stage build
├── Makefile                         ← make run, make test, make docker-up ...
└── go.mod
```

---

## แต่ละ Layer คืออะไร และต้อง implement อะไรที่ไหน

### 1. Domain Layer — `internal/domain/`

> **กฎ:** ห้าม import อะไรนอกจาก standard library

| ไฟล์ | ต้องทำอะไร |
|------|-----------|
| `entity/user.go` | สร้าง struct ที่แทน business concept, ใส่ domain logic/validation เล็กๆ เช่น `NewUser()`, `IsAdmin()` |
| `repository/user_repository.go` | ประกาศ **interface** ที่บอกว่า "ต้องการ method อะไรจาก DB" — ห้ามใส่ implementation |

**เมื่อเพิ่ม domain ใหม่ เช่น Product:**
```
internal/domain/entity/product.go
internal/domain/repository/product_repository.go
```

---

### 2. Use Case Layer — `internal/usecase/`

> **กฎ:** รู้จักแค่ Domain Layer, ห้าม import Gin หรือ GORM

| ไฟล์ | ต้องทำอะไร |
|------|-----------|
| `dto.go` | กำหนด Request/Response struct พร้อม validation tag (`binding:"required"`) |
| `user_usecase.go` | ประกาศ **interface** ของ use case (ใช้ใน handler) |
| `user_usecase_impl.go` | **Logic จริงทั้งหมดอยู่ที่นี่**: bcrypt, JWT, business rules, เรียก repository |
| `user_usecase_test.go` | Unit test โดย mock repository — ทดสอบ logic โดยไม่ต้องมี DB |

**ตัวอย่าง Business Rules ที่เหมาะอยู่ใน Use Case:**
- ตรวจว่า email ซ้ำไหมก่อน register
- hash password ก่อนบันทึก
- สร้าง JWT หลัง login สำเร็จ
- ตรวจ permission ก่อนลบ

---

### 3. Repository Layer — `internal/repository/postgres/`

> **กฎ:** ห้ามมี Business Logic, ทำหน้าที่แค่ CRUD กับ DB

| ไฟล์ | ต้องทำอะไร |
|------|-----------|
| `model/user_model.go` | GORM struct พร้อม tags, `TableName()`, แปลง `ToDomain()` / `FromDomain()` |
| `user_repository.go` | implement repository interface โดยใช้ GORM, แปลง entity ↔ model |

**ทำไมต้องแยก model กับ entity?**
เพราะ GORM มี `DeletedAt`, `gorm.Model` และ tags เฉพาะของมัน
ถ้า domain entity รู้จัก GORM → Business Logic ผูกติดกับ Framework → refactor ยาก

---

### 4. Infrastructure Layer — `internal/infrastructure/`

> **กฎ:** เป็นที่สำหรับ "เชื่อมต่อ external" เท่านั้น

| ไฟล์ | ต้องทำอะไร |
|------|-----------|
| `database/postgres.go` | เปิด connection, ตั้ง connection pool, รัน AutoMigrate |

เพิ่ม external service ใหม่ที่นี่ เช่น:
- `infrastructure/cache/redis.go`
- `infrastructure/email/smtp.go`
- `infrastructure/storage/s3.go`

---

### 5. Delivery Layer — `internal/delivery/http/`

> **กฎ:** ห้ามมี Business Logic, ทำหน้าที่แค่รับ-ส่ง HTTP

| ไฟล์ | ต้องทำอะไร |
|------|-----------|
| `handler/user_handler.go` | Parse JSON body, bind + validate, เรียก use case, ส่ง response |
| `middleware/auth.go` | ตรวจ JWT, ใส่ user_id/role ใน Gin context |
| `middleware/cors.go` | เพิ่ม CORS headers |
| `middleware/logger.go` | Log ทุก request พร้อม latency, status |
| `middleware/request_id.go` | Inject unique request ID |
| `router/router.go` | กำหนด route ทั้งหมด, เชื่อม middleware + handler |

---

### 6. Shared Package — `pkg/`

| Package | ต้องทำอะไร |
|---------|-----------|
| `config` | อ่าน environment variables ผ่าน `godotenv` |
| `apperror` | Custom error types พร้อม HTTP code → `apperror.ErrNotFound("msg")` |
| `response` | Standard JSON envelope — ใช้ใน handler เสมอ |
| `logger` | Global zap logger — call `logger.Info(...)`, `logger.Error(...)` |

---

## Flow ของ Request

ตัวอย่าง `POST /api/v1/auth/login`:

```
HTTP Request
    │
    ▼
[Middleware Chain]
  RequestID → RequestLogger → CORS → gin.Recovery()
    │
    ▼
[Handler: user_handler.Login]
  1. c.ShouldBindJSON(&req)     ← parse + validate JSON
  2. uc.Login(ctx, req)         ← เรียก Use Case
    │
    ▼
[Use Case: user_usecase_impl.Login]
  1. repo.FindByEmail(ctx, email)  ← เรียก Repository Interface
  2. bcrypt.CompareHashAndPassword
  3. generateToken(user)
  return LoginResponse
    │
    ▼
[Repository: postgres.FindByEmail]
  1. gorm.Where("email = ?").First(&model)
  2. model.ToDomain()              ← แปลง GORM model → domain entity
  return *entity.User
    │
    ▼
[Back to Handler]
  response.Success(c, result)      ← เขียน JSON response
    │
    ▼
HTTP Response: { "success": true, "data": { "token": "..." } }
```

---

## กฎที่ต้องรู้ (Dependency Rule)

```
Domain  ←  UseCase  ←  Repository
                   ←  Delivery (Handler)
                   ←  Infrastructure
```

**Arrow หมายถึง "รู้จัก / import"**

- Domain ไม่รู้จักใคร
- UseCase รู้จัก Domain เท่านั้น (ผ่าน interface)
- Repository รู้จัก Domain (ต้อง implement interface ของมัน)
- Handler รู้จัก UseCase interface
- `pkg/` ใครก็ import ได้

---

## วิธีเพิ่ม Feature ใหม่

สมมติต้องการเพิ่ม **Product CRUD**:

### ขั้นตอนที่ 1 — Domain
```go
// internal/domain/entity/product.go
type Product struct {
    ID    uint
    Name  string
    Price float64
    // ...
}
```

```go
// internal/domain/repository/product_repository.go
type ProductRepository interface {
    Create(ctx context.Context, p *entity.Product) error
    FindByID(ctx context.Context, id uint) (*entity.Product, error)
    // ...
}
```

### ขั้นตอนที่ 2 — Use Case
```go
// internal/usecase/product/dto.go
type CreateProductRequest struct {
    Name  string  `json:"name"  binding:"required"`
    Price float64 `json:"price" binding:"required,gt=0"`
}

// internal/usecase/product/product_usecase.go
type UseCase interface {
    Create(ctx context.Context, req CreateProductRequest) (*ProductResponse, error)
    // ...
}

// internal/usecase/product/product_usecase_impl.go
// implement ที่นี่
```

### ขั้นตอนที่ 3 — Repository
```go
// internal/repository/postgres/model/product_model.go
type Product struct {
    gorm.Model
    Name  string
    Price float64
}

// internal/repository/postgres/product_repository.go
// implement ProductRepository interface
```

### ขั้นตอนที่ 4 — Handler + Router
```go
// internal/delivery/http/handler/product_handler.go
type ProductHandler struct { uc productUC.UseCase }

// internal/delivery/http/router/router.go
// เพิ่ม route ใน Setup()
products := protected.Group("/products")
{
    products.POST("", r.productHandler.Create)
    products.GET("/:id", r.productHandler.GetByID)
}
```

### ขั้นตอนที่ 5 — Wire ใน main.go
```go
// cmd/server/main.go
productRepo    := postgresRepo.NewProductRepository(db)
productUseCase := productUC.NewUseCase(productRepo, cfg)
productHandler := handler.NewProductHandler(productUseCase)

r := router.New(cfg, userHandler, productHandler)
```

---

## Tech Stack

| Category | Library | เหตุผล |
|----------|---------|--------|
| HTTP Framework | `gin-gonic/gin` | เร็ว, ecosystem ใหญ่, built-in validation |
| ORM | `gorm.io/gorm` | ใช้งานง่าย, รองรับ AutoMigrate, soft delete |
| Database | PostgreSQL | Relational DB ที่แข็งแกร่ง |
| Auth | `golang-jwt/jwt/v5` | JWT standard, ปลอดภัย |
| Password | `golang.org/x/crypto/bcrypt` | Industry standard สำหรับ hash password |
| Logger | `go.uber.org/zap` | เร็วมาก, structured logging |
| Config | `joho/godotenv` | อ่าน .env file |
| Testing | `stretchr/testify` | Assertions + Mock ที่นิยมมากที่สุด |

---

## การติดตั้งและรัน

### Prerequisites
- Go 1.22+
- Docker + Docker Compose (สำหรับ local DB)

### วิธีรัน (Local Development)

```bash
# 1. Clone และเข้าโฟลเดอร์
git clone <repo-url>
cd gin-template

# 2. สร้าง .env จาก template
make env        # หรือ: cp .env.example .env

# 3. เปิด PostgreSQL ด้วย Docker
make docker-up  # หรือ: docker compose up -d postgres

# 4. รัน server
make run        # หรือ: go run ./cmd/server
```

เซิร์ฟเวอร์จะรันที่ `http://localhost:8080`

### วิธีรัน Test

```bash
make test               # รัน unit test ทั้งหมด
make test-coverage      # + สร้าง coverage.html
```

### วิธี Build Binary

```bash
make build      # ได้ไฟล์ bin/server
./bin/server
```

---

## API Endpoints

### Public (ไม่ต้อง Token)

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check |
| `POST` | `/api/v1/auth/register` | สมัครสมาชิก |
| `POST` | `/api/v1/auth/login` | เข้าสู่ระบบ → ได้ JWT |

### Protected (ต้องใส่ `Authorization: Bearer <token>`)

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `GET` | `/api/v1/me` | any | ดู profile ตัวเอง |
| `GET` | `/api/v1/users` | admin | ดู users ทั้งหมด |
| `GET` | `/api/v1/users/:id` | admin | ดู user ตาม ID |
| `PUT` | `/api/v1/users/:id` | admin | แก้ไข user |
| `DELETE` | `/api/v1/users/:id` | admin | ลบ user |

### Response Format

ทุก endpoint ตอบกลับด้วย format เดียวกัน:

```json
// Success
{ "success": true, "data": { ... } }

// Error
{ "success": false, "error": "error message" }
```

### ตัวอย่าง Request

```bash
# Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","password":"password123"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"password123"}'

# Get profile (ใส่ token จาก login)
curl http://localhost:8080/api/v1/me \
  -H "Authorization: Bearer <token>"
```

---

## Best Practices ที่ใช้ใน Template นี้

### 1. Dependency Inversion
Use case ไม่รู้จัก implementation จริงของ repository — รู้แค่ interface
→ เปลี่ยน database ได้โดยไม่แตะ business logic

### 2. Constructor Injection
ทุก struct รับ dependency ผ่าน `New...()` function
→ ง่ายต่อการ test (inject mock ได้) และ explicit dependencies

### 3. Custom Error Types
`apperror.ErrNotFound("user not found")` พร้อม HTTP status code
→ delivery layer แปลง error เป็น HTTP response ได้อัตโนมัติ ไม่ต้องเขียน switch ซ้ำ

### 4. Standard Response Envelope
`response.Success()`, `response.Error()`, `response.Created()`
→ Client รู้ว่า response shape เป็นแบบเดียวกันเสมอ

### 5. DTO แยกจาก Entity
- Entity = domain model (ไม่มี json/binding tags)
- DTO = สิ่งที่รับ/ส่งผ่าน HTTP (มี validation tags)
→ ป้องกัน over-posting, ควบคุม field ที่ expose ได้

### 6. Soft Delete
GORM จัดการ `deleted_at` ให้อัตโนมัติ — ข้อมูลไม่หายจริงจาก DB
→ สามารถ restore ได้, มี audit trail

### 7. Graceful Shutdown
รอให้ request ที่ค้างอยู่ finish ก่อน shutdown (30 วินาที)
→ ไม่ทิ้ง request กลางคัน

### 8. Connection Pool
```go
sqlDB.SetMaxIdleConns(10)
sqlDB.SetMaxOpenConns(100)
sqlDB.SetConnMaxLifetime(time.Hour)
```
→ ป้องกัน connection exhaustion ใน high-traffic

### 9. Security
- Password: bcrypt DefaultCost (never store plaintext)
- JWT: HS256, กำหนด expiry
- User enumeration prevention: login error บอกแค่ "invalid email or password"
- Request ID: trace ได้ทุก request ใน logs

### 10. Structured Logging
ทุก log entry มี field: status, method, path, latency, ip, request_id
→ หา bug และ monitor performance ได้ง่าย

---

## การ Deploy ด้วย Docker

```bash
# Build + run ทั้ง App และ Postgres
cp .env.example .env
# แก้ค่า JWT_SECRET ใน .env ก่อน!

docker compose up -d

# ดู logs
make docker-logs

# หยุด
make docker-down
```

**Dockerfile** ใช้ multi-stage build:
1. Stage `builder`: compile Go binary
2. Stage `alpine`: copy แค่ binary → image เล็ก (~15MB)

---

## การเปลี่ยน Module Name

Template นี้ใช้ module name `github.com/example/gin-template`
เมื่อนำไปใช้จริง ให้เปลี่ยนเป็น repo ของคุณ:

```bash
# macOS/Linux
find . -type f -name "*.go" | xargs sed -i '' 's|github.com/example/gin-template|github.com/yourusername/yourproject|g'
sed -i '' 's|github.com/example/gin-template|github.com/yourusername/yourproject|g' go.mod

# Windows (PowerShell)
Get-ChildItem -Recurse -Filter "*.go" | ForEach-Object {
    (Get-Content $_) -replace 'github.com/example/gin-template','github.com/yourusername/yourproject' | Set-Content $_
}
```
