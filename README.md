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

| Method | Endpoint           | Deskripsi                                   | Auth   | Rate Limit    |
| ------ | ------------------ | ------------------------------------------- | ------ | ------------- |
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

> **Catatan:** Customer diidentifikasi menggunakan kombinasi tiga field: `tenant_id` + `customer_external_id` + `channel`. Hal ini memungkinkan customer yang sama memiliki identitas terpisah di setiap channel — misalnya username `john_doe` di Instagram dan Telegram akan tercatat sebagai dua customer yang berbeda karena channel-nya berbeda.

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
| `limit`          | int    | Item per halaman (default: 10)                 |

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
| POST   | `/ws/ticket` | Dapatkan tiket sementara WebSocket  | Bearer    |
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

---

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

**5. Composite index** dengan prefix `tenant_id` dibuat di setiap tabel agar semua query multi-tenant langsung hit index tanpa full scan:

```sql
-- Contoh di tabel conversations:
KEY `idx_conv_tenant_status_msg`  (`tenant_id`, `status`, `last_message_at` DESC)
KEY `idx_conv_tenant_agent_msg`   (`tenant_id`, `assigned_agent_id`, `last_message_at` DESC)

-- Contoh di tabel tickets:
KEY `idx_tickets_tenant_status`   (`tenant_id`, `status`)
KEY `idx_tickets_tenant_created`  (`tenant_id`, `created_at` DESC)

-- Contoh di tabel users:
KEY `idx_users_tenant_role_status` (`tenant_id`, `role`, `status`)
```

### Keamanan Isolasi

- User dari tenant A **tidak bisa** mengakses data tenant B
- Semua operasi CRUD melewati filter `tenant_id` di layer repository
- Foreign key constraint menjaga integritas data dalam satu tenant
- Validasi silang tenant dilakukan sebelum operasi kritis — contoh: assign agent memvalidasi bahwa agent berada di tenant yang sama dengan conversation

---
