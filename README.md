# Sociomile — Customer Support Platform

> Platform customer support multi-tenant yang mensimulasikan alur:
> **Channel → Conversation → Agent Assignment → Reply → Ticket Escalation**

---

## Daftar Isi

- [Cara Menjalankan](#cara-menjalankan)
- [Environment Variables](#environment-variables)
- [Daftar Endpoint API](#daftar-endpoint-api)
- [Arsitektur](#arsitektur)
- [Pendekatan Multi-Tenancy](#pendekatan-multi-tenancy)
- [Asumsi dan Trade-off](#asumsi-dan-trade-off)

---

## Cara Menjalankan

### Prasyarat

- [Docker](https://www.docker.com/) & Docker Compose
- Go 1.21+

### Dengan Docker Compose (Rekomendasi)

```bash
# 1. Clone repository
git clone https://github.com/your-org/sociomile.git
cd sociomile

# 2. Copy environment file
cp .env.example .env
# Edit .env sesuai kebutuhan

# 3. Jalankan semua service (app + MySQL + Redis)
docker-compose up --build
```

Server berjalan di: `http://localhost:7001`  
Swagger UI: `http://localhost:7001/swagger/index.html`

### Tanpa Docker (Local Development)

```bash
# 1. Pastikan MySQL dan Redis sudah berjalan

# 2. Install dependencies
go mod tidy

# 3. Copy & sesuaikan environment
cp .env.example .env

# 4. Import schema database
mysql -u root -p sociomile < migrations/schema.sql

# 5. Jalankan aplikasi
go run main.go
```

### Generate Swagger Docs (Opsional)

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init
```

---

## Environment Variables

| Variable         | Deskripsi                              | Default          |
| ---------------- | -------------------------------------- | ---------------- |
| `APP_PORT`       | Port server HTTP                       | `7001`           |
| `GIN_MODE`       | Mode Gin (`debug` / `release`)         | `debug`          |
| `DB_HOST`        | Host database MySQL                    | `localhost`      |
| `DB_PORT`        | Port database MySQL                    | `3306`           |
| `DB_USER`        | Username database                      | —                |
| `DB_PASSWORD`    | Password database                      | —                |
| `DB_NAME`        | Nama database                          | `sociomile`      |
| `JWT_SECRET`     | Secret key untuk signing JWT token     | —                |
| `REDIS_ADDR`     | Alamat Redis (`host:port`)             | `localhost:6379` |
| `REDIS_PASSWORD` | Password Redis (kosong jika tidak ada) | —                |

Contoh `.env`:

```env
APP_PORT=7001
GIN_MODE=debug

DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=secret
DB_NAME=sociomile

JWT_SECRET=your-super-secret-jwt-key-here

REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
```

> **Catatan:** Jika Redis tidak tersedia, aplikasi tetap berjalan namun rate limiting pada endpoint webhook dinonaktifkan secara otomatis.

---

## Daftar Endpoint API

Dokumentasi lengkap tersedia via Swagger: `http://localhost:7001/swagger/index.html`

### Auth

| Method | Endpoint         | Deskripsi            |
| ------ | ---------------- | -------------------- |
| POST   | `/auth/register` | Registrasi user baru |
| POST   | `/auth/login`    | Login, mendapat JWT  |

**Register — request body:**

```json
{
  "username": "john_agent",
  "email": "john@company.com",
  "password": "secret123",
  "role": "agent",
  "tenantId": 1
}
```

Role yang valid: `admin`, `agent`

**Login — request body:**

```json
{
  "email": "john@company.com",
  "password": "secret123"
}
```

---

### Tenant

| Method | Endpoint      | Deskripsi           |
| ------ | ------------- | ------------------- |
| POST   | `/tenant`     | Buat tenant baru    |
| GET    | `/tenant`     | List semua tenant   |
| GET    | `/tenant/:id` | Detail tenant by ID |

---

### Channel (Simulasi Webhook)

| Method | Endpoint           | Deskripsi                                   | Auth      | Rate Limit    |
| ------ | ------------------ | ------------------------------------------- | --------- | ------------- |
| POST   | `/channel/webhook` | Simulasi pesan masuk dari channel eksternal | Public | 100 req/menit |

**Request body:**

```json
{
  "tenant_id": 1,
  "customer_external_id": "wa_628123456789",
  "customer_name": "Budi Santoso",
  "channel": "whatsapp",
  "message_type": "text",
  "message": "Halo, saya butuh bantuan"
}
```

Sistem akan otomatis:

1. Mencari atau membuat **customer** berdasarkan `customer_external_id` + `channel` + `tenant_id`
2. Mencari **conversation aktif** (status bukan `closed`) atau membuat conversation baru
3. Menyimpan **pesan** ke conversation
4. Mengirim **event** via WebSocket ke admin yang sedang online

---

### Conversations

> Semua endpoint memerlukan header: `Authorization: Bearer <token>`

| Method | Endpoint                       | Deskripsi                           | Role           |
| ------ | ------------------------------ | ----------------------------------- | -------------- |
| GET    | `/conversations`               | List conversations dengan filter    | admin, agent   |
| GET    | `/conversations/:id`           | Detail conversation + messages      | admin, agent   |
| POST   | `/conversations/:id/message`   | Agent reply ke conversation         | admin, agent   |
| PATCH  | `/conversations/:id/assign`    | Assign agent ke conversation        | admin, agent   |
| PATCH  | `/conversations/:id/status`    | Update status conversation          | admin, agent   |
| PATCH  | `/conversations/:id/read`      | Mark conversation sebagai read      | admin, agent   |
| POST   | `/conversations/:id/escalate`  | Escalate conversation ke ticket     | **agent only** |
| POST   | `/conversations/:id/subscribe` | Subscribe WebSocket ke conversation | admin, agent   |

**Query params — GET `/conversations`:**

| Param            | Tipe   | Deskripsi                                      |
| ---------------- | ------ | ---------------------------------------------- |
| `status`         | string | Filter: `open`, `assigned`, `closed`           |
| `assigned_agent` | int    | Filter by agent ID (hanya berlaku untuk admin) |
| `page`           | int    | Nomor halaman (default: 1)                     |
| `limit`          | int    | Item per halaman (default: 10)       |

> **Catatan:** Role `agent` hanya melihat conversation yang di-assign ke mereka sendiri. Filter dari query diabaikan untuk role agent.

**Agent reply — request body:**

```json
{
  "message": "Terima kasih sudah menghubungi kami, kami akan segera membantu."
}
```

**Assign agent — request body:**

```json
{
  "agentId": 2
}
```

**Update status — request body:**

```json
{
  "status": "closed"
}
```

Status yang valid: `open`, `assigned`, `closed`

**Escalate ke ticket — request body:**

```json
{
  "title": "Produk rusak, perlu penanganan lebih lanjut",
  "description": "Customer melaporkan produk yang diterima dalam kondisi rusak.",
  "priority": "high"
}
```

Priority yang valid: `low`, `medium`, `high`

---

### Tickets

| Method | Endpoint              | Deskripsi                | Role           |
| ------ | --------------------- | ------------------------ | -------------- |
| GET    | `/tickets`            | List semua ticket tenant | admin, agent   |
| PATCH  | `/tickets/:id/status` | Update status ticket     | **admin only** |

**Update ticket status — request body:**

```json
{
  "status": "in_progress"
}
```

Status ticket yang valid: `open`, `in_progress`, `resolved`, `closed`

**Aturan escalation:**

- Hanya `agent` yang bisa melakukan escalate
- 1 conversation hanya bisa di-escalate menjadi **maksimal 1 ticket**
- Setelah escalate, conversation tetap ada dan ticket terhubung ke conversation
- Hanya `admin` yang bisa mengubah status ticket

---

### WebSocket

| Method | Endpoint     | Deskripsi                           | Auth      |
| ------ | ------------ | ----------------------------------- | --------- |
| POST   | `/ws/ticket` | Dapatkan tiket sementara WebSocket  |  Bearer |
| GET    | `/ws`        | Koneksi WebSocket menggunakan tiket | via tiket |

**Cara koneksi WebSocket:**

```
Step 1: POST /ws/ticket  (dengan Authorization: Bearer <token>)
        → Response: { "ticket": "550e8400-e29b-41d4-a716-446655440000" }

Step 2: GET /ws?ticket=550e8400-e29b-41d4-a716-446655440000
        → Upgrade ke WebSocket connection
```

Tiket WebSocket berlaku selama **30 detik** dan hanya bisa digunakan **sekali**.

**Event yang diterima via WebSocket:**

| Event Type                    | Diterima Oleh                       |
| ----------------------------- | ----------------------------------- |
| `webhook.received`            | Admin, subscriber conversation room |
| `conversation.created`        | Admin                               |
| `conversation.assigned`       | Agent yang di-assign, Admin         |
| `conversation.replied`        | Subscriber conversation room, Admin |
| `conversation.status_changed` | Subscriber conversation room, Admin |
| `ticket.created`              | Admin                               |
| `ticket.status_changed`       | Admin                               |

---

## Arsitektur

```
sociomile/
├── main.go                        # Entry point
├── internal/
│   ├── app/                       # Bootstrap: inisialisasi dependency & wiring
│   └── router/                    # Route registration & middleware setup
├── middleware/                    # JWT auth, Role-based access, Logger, Rate limiter
├── modules/                       # Domain modules (feature-based)
│   ├── auth/
│   │   ├── handler/               # HTTP handler layer
│   │   ├── services/              # Business logic layer
│   │   ├── repositories/          # Data access layer
│   │   ├── interfaces/            # Abstraction/contract layer
│   │   ├── models/                # GORM model
│   │   └── dto/                   # Request & response struct
│   ├── channel/                   # Simulasi webhook channel eksternal
│   ├── conversation/              # Conversation & message management
│   ├── ticket/                    # Ticket escalation & management
│   ├── tenant/                    # Tenant management
│   └── customer/                  # Customer model
└── pkg/                           # Shared packages
    ├── database/                  # MySQL connection (GORM) dengan retry logic
    ├── events/                    # Pub/Sub event system & activity logger
    ├── redis/                     # Redis client & config
    ├── websocket/                 # Hub, Client, WebSocket handler
    ├── response/                  # Standarisasi format HTTP response
    ├── validator/                 # Custom error types
    └── logger/                    # Structured logging (slog)
```

### Pola Arsitektur Per Module

Setiap module mengikuti **4-layer architecture**:

```mermaid
flowchart TB
    subgraph External
        A[HTTP Request]
    end
    
    subgraph "Handler Layer"
        B[Handler<br/>Parse & Validate]
    end
    
    subgraph "Service Layer"
        C[Service<br/>Business Logic]
        D[Event Publisher]
    end
    
    subgraph "Repository Layer"
        E[Repository<br/>Data Access]
    end
    
    subgraph "Database Layer"
        F[(MySQL)]
    end
    
    A --> B
    B --> C
    C --> D
    C --> E
    E --> F
```

Komunikasi antar layer menggunakan **interface** sehingga mudah di-mock untuk unit testing.

### Event System (Pub/Sub)

```mermaid
flowchart TD
    A[Service.method] --> B[Publisher.Publish event]
    B --> C[async goroutine]
    C --> D{Subscribers}
    D --> E[ActivityLogger]
    D --> F[WebSocketSubscriber]
    E --> G[INSERT to activity_logs]
    F --> H[broadcast via Hub]
    H --> I[Client receives real-time event]
```

Event diproses **asynchronous** sehingga tidak memblokir request utama.

### WebSocket Architecture

```mermaid
flowchart TD
    A[Client] -->|POST /ws/ticket + JWT| B[API]
    B -->|Generate| C[Redis UUID TTL 30s]
    C -->|Return| D[ticket_uuid]
    D -->|One-time use| A
    
    A -->|GET /ws?ticket=UUID| E[WebSocket Server]
    E -->|Validate| C
    C -->|Valid + User Info| E
    
    E -->|Upgrade| F[WebSocket Hub]
    F --> G[hub.register client]
    G --> H{Routing}
    
    H -->|1| I[SendToUser userID]
    H -->|2| J[SendToRoleInTenant tenantID, role]
    H -->|3| K[SendToRoom conversationID]
    
    I --> L[Client Receive Events]
    J --> L
    K --> L
```

## Pendekatan Multi-Tenancy

Sistem menggunakan pendekatan **Shared Database, Shared Schema** dengan isolasi data berbasis `tenant_id`.

### Implementasi

**1. Setiap tabel domain memiliki kolom `tenant_id`:**

```
users         (tenant_id, ...)
customers     (tenant_id, ...)
conversations (tenant_id, ...)
tickets       (tenant_id, ...)
activity_logs (tenant_id, ...)
```

**2. `tenant_id` diambil dari JWT token** — bukan dari request body — sehingga user tidak bisa mengakses data tenant lain:

```go
// Di middleware JWT, tenant_id di-inject ke context
ctx := context.WithValue(c.Request.Context(), tenantIDKey, claims.TenantID)

// Di setiap service, tenant_id diambil dari context
tenantID := middleware.GetTenantIDFromContext(ctx)
```

**3. Setiap query selalu menyertakan filter `tenant_id`:**

```sql
SELECT * FROM conversations WHERE tenant_id = ? AND id = ?
SELECT * FROM tickets       WHERE tenant_id = ? AND id = ?
SELECT * FROM users         WHERE tenant_id = ? AND id = ?
```

**4. Untuk webhook** (tanpa JWT), `tenant_id` diambil dari request body.

**5. Index database** dibuat pada kolom `tenant_id` di setiap tabel untuk performa query multi-tenant.

### Keamanan Isolasi

- User dari tenant A **tidak bisa** mengakses data tenant B
- Semua operasi CRUD melewati filter `tenant_id` di layer repository
- Foreign key constraint menjaga integritas data dalam satu tenant

---

## Asumsi dan Trade-off

### Asumsi

1. **Satu conversation aktif per customer** — jika customer mengirim pesan baru, sistem memakai conversation yang masih `open` atau `assigned`. Conversation baru dibuat hanya jika tidak ada yang aktif.

2. **Agent hanya bisa reply conversation yang di-assign ke mereka** — admin bisa reply conversation mana pun dalam tenant yang sama.

3. **Tenant management tidak memerlukan autentikasi** — endpoint dibiarkan publik untuk kemudahan setup awal. Dalam production seharusnya dilindungi.

4. **WebSocket menggunakan one-time ticket** (bukan JWT langsung di query string) untuk menghindari token exposure di server log.

5. **Deteksi "conversation baru"** pada channel service menggunakan threshold 1 menit dari `created_at` untuk trigger event `conversation.created` — pendekatan pragmatis karena waktu insert dan check sangat berdekatan.

### Trade-off

| Keputusan                                   | Alasan                                                | Konsekuensi                                                            |
| ------------------------------------------- | ----------------------------------------------------- | ---------------------------------------------------------------------- |
| **Shared schema multi-tenancy**             | Lebih sederhana diimplementasikan dan di-maintain     | Scaling per-tenant lebih sulit, risiko noisy neighbor pada query berat |
| **Raw SQL di repository**                   | Kontrol penuh atas query, mudah optimasi dengan index | Lebih verbose; harus disiplin menggunakan parameterized query          |
| **Redis opsional**                          | Aplikasi tetap jalan tanpa Redis                      | Rate limiting tidak aktif jika Redis down, tidak ada caching           |
| **Unread count di kolom tabel**             | Menghindari COUNT query berat setiap list request     | Risiko inkonsistensi jika update gagal di tengah transaksi             |
| **SELECT FOR UPDATE sebelum create ticket** | Mencegah race condition duplikat ticket               | Sedikit overhead query tambahan, tapi lebih aman                       |
| **Activity log diproses di goroutine**      | Tidak memblokir request utama                         | Jika goroutine panic, log bisa hilang (sudah ada recover handler)      |
