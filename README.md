# RabbitMQ Order System

ระบบตัวอย่างสำหรับประมวลผลคำสั่งซื้อแบบ asynchronous ด้วย Go, RabbitMQ, PostgreSQL, Prometheus และ Grafana

โปรเจกต์นี้แยกการทำงานเป็น 2 process หลัก:

- **API Service** รับ HTTP request สำหรับสร้างและอ่านข้อมูล order
- **Worker Service** ดึง message จาก RabbitMQ เพื่อประมวลผล order แบบ background

เมื่อ client สร้าง order ผ่าน API ระบบจะบันทึกข้อมูลลง PostgreSQL ก่อน จากนั้น publish event เข้า RabbitMQ ให้ worker ดึงไปประมวลผลต่อ ทำให้ API ตอบกลับได้เร็วและงานที่ใช้เวลานานถูกแยกออกไปทำแบบ asynchronous

## สารบัญ

- [ภาพรวมการทำงาน](#ภาพรวมการทำงาน)
- [Tech Stack](#tech-stack)
- [โครงสร้างโปรเจกต์](#โครงสร้างโปรเจกต์)
- [Environment Variables](#environment-variables)
- [การติดตั้งและรันบนเครื่อง](#การติดตั้งและรันบนเครื่อง)
- [การทดสอบ API](#การทดสอบ-api)
- [RabbitMQ Retry และ DLQ](#rabbitmq-retry-และ-dlq)
- [Monitoring](#monitoring)
- [การ Build](#การ-build)
- [แนวทาง Deploy](#แนวทาง-deploy)
- [สิ่งที่ควรปรับปรุงต่อ](#สิ่งที่ควรปรับปรุงต่อ)

## ภาพรวมการทำงาน

Flow หลักของระบบ:

1. Client เรียก `POST /api/v1/orders`
2. API validate request body
3. API สร้าง order ใน PostgreSQL ด้วยสถานะ `PENDING`
4. API publish event `order.created` ไปยัง RabbitMQ exchange `order.exchange`
5. Worker consume message จาก queue `order.created.queue`
6. Worker อ่าน order จาก PostgreSQL
7. Worker เปลี่ยนสถานะเป็น `PROCESSING`
8. Worker จำลองการประมวลผลประมาณ 5 วินาที
9. Worker เปลี่ยนสถานะเป็น `COMPLETED`
10. ถ้าประมวลผลล้มเหลว ระบบจะ retry และส่งเข้า DLQ เมื่อ retry เกินจำนวนที่กำหนด

```mermaid
flowchart LR
    Client[Client] --> API[API Service]
    API --> DB[(PostgreSQL)]
    API --> MQ[RabbitMQ]
    MQ --> Worker[Worker Service]
    Worker --> DB
    API --> Metrics[/Metrics/]
    Worker --> Metrics
    Metrics --> Prometheus[Prometheus]
    Prometheus --> Grafana[Grafana]
```

## Tech Stack

- **Go** ภาษาหลักของระบบ
- **Gin** สำหรับ HTTP routing และ middleware
- **Viper** สำหรับโหลด config จาก `.env` และ environment variables
- **PostgreSQL** สำหรับเก็บข้อมูล order
- **pgx** สำหรับเชื่อมต่อ PostgreSQL
- **RabbitMQ** สำหรับ message queue
- **amqp091-go** สำหรับเชื่อมต่อ RabbitMQ
- **Prometheus** สำหรับเก็บ metrics
- **Grafana** สำหรับแสดง dashboard
- **Docker Compose** สำหรับรัน infrastructure บนเครื่อง local

## โครงสร้างโปรเจกต์

```text
cmd/
  api/
    mian.go                    entrypoint ของ API service
  worker/
    main.go                    entrypoint ของ Worker service

internal/
  adapter/
    http/
      handler/                 HTTP handlers
      middleware/              HTTP middleware เช่น metrics
    postgres/                  PostgreSQL connection และ repository
    rabbitmq/                  RabbitMQ publisher และ consumer
  config/                      โหลด config จาก .env หรือ environment variables
  domain/                      model, request, event และ status
  observability/               Prometheus metrics
  port/                        interfaces ของระบบ
  response/                    helper สำหรับ response format
  router/                      register routes
  service/                     business logic ของ order

database_schema.sql            SQL สำหรับสร้างตาราง orders
docker-compose.yml             local infrastructure
prometheus.yml                 Prometheus scrape config
PROJECT_GUIDE_TH.md            คู่มือภาษาไทยฉบับละเอียด
```

## Endpoint

| Method | Path | คำอธิบาย |
| --- | --- | --- |
| `GET` | `/api/v1/health` | ตรวจสถานะ API |
| `POST` | `/api/v1/orders` | สร้าง order และ publish event |
| `GET` | `/api/v1/orders/:id` | อ่านข้อมูล order ตาม id |
| `GET` | `/metrics` | Prometheus metrics endpoint |

## Order Status

| Status | ความหมาย |
| --- | --- |
| `PENDING` | order ถูกสร้างแล้ว รอ worker ประมวลผล |
| `PROCESSING` | worker กำลังประมวลผล |
| `COMPLETED` | worker ประมวลผลสำเร็จ |
| `FAILED` | status ที่เตรียมไว้สำหรับกรณีล้มเหลว |

## Environment Variables

ระบบโหลด config จาก `.env` ถ้ามี และสามารถอ่านจาก environment variables ของเครื่องหรือ platform ตอน deploy ได้

| Variable | Default | คำอธิบาย |
| --- | --- | --- |
| `APP_NAME` | `rabbitmq-order-system` | ชื่อ service |
| `APP_PORT` | `8080` | port ของ API |
| `APP_ENV` | `local` | environment เช่น `local`, `staging`, `production` |
| `DB_HOST` | `localhost` | host ของ PostgreSQL |
| `DB_PORT` | `5432` | port ของ PostgreSQL |
| `DB_USER` | `app` | username ของ PostgreSQL |
| `DB_PASSWORD` | `password` | password ของ PostgreSQL |
| `DB_NAME` | `orderdb` | database name |
| `RABBITMQ_URL` | `amqp://guest:guest@localhost:5672/` | RabbitMQ connection string |
| `ORDER_QUEUE_NAME` | `order.created.queue` | queue หลักของ order created event |
| `ORDER_ROUTING_KEY` | `order.created` | routing key สำหรับ publish/consume event |
| `WORKER_CONCURRENCY` | `1` | config ที่เตรียมไว้สำหรับจำนวน worker |
| `ORDER_RETRY_QUEUE_NAME` | `order.retry.queue` | ชื่อ retry queue |
| `ORDER_DLQ_NAME` | `order.dlq.queue` | ชื่อ dead-letter queue |
| `MAX_RETRY` | `3` | จำนวน retry สูงสุด |
| `RETRY_TTL_MS` | `10000` | ระยะเวลารอก่อน retry หน่วย milliseconds |
| `PREFETCH_COUNT` | `1` | จำนวน message ที่ consumer รับมาประมวลผลพร้อมกัน |

ตัวอย่างไฟล์ `.env` สำหรับ local:

```env
APP_NAME=rabbitmq-order-system
APP_PORT=8080
APP_ENV=local

DB_HOST=localhost
DB_PORT=5432
DB_USER=app
DB_PASSWORD=password
DB_NAME=orderdb

RABBITMQ_URL=amqp://guest:guest@localhost:5672/
ORDER_QUEUE_NAME=order.created.queue
ORDER_ROUTING_KEY=order.created
WORKER_CONCURRENCY=1
ORDER_RETRY_QUEUE_NAME=order.retry.queue
ORDER_DLQ_NAME=order.dlq.queue
MAX_RETRY=3
RETRY_TTL_MS=10000
PREFETCH_COUNT=1
```

## การติดตั้งและรันบนเครื่อง

Prerequisites:

- Go ตาม version ที่กำหนดใน `go.mod`
- Docker
- Docker Compose
- curl, Postman หรือ HTTP client อื่นสำหรับทดสอบ API

ติดตั้ง Go dependencies:

```bash
go mod download
```

เปิด local infrastructure:

```bash
docker compose up -d
```

บริการที่ Docker Compose เปิดให้:

| Service | URL/Port | Credential |
| --- | --- | --- |
| PostgreSQL | `localhost:5432` | `app` / `password` |
| RabbitMQ AMQP | `localhost:5672` | `guest` / `guest` |
| RabbitMQ Management | `http://localhost:15672` | `guest` / `guest` |
| Prometheus | `http://localhost:9090` | ไม่ต้อง login |
| Grafana | `http://localhost:3000` | `admin` / `admin` |

สร้างตาราง `orders`:

```bash
docker exec -i rabbitmq_order_postgres psql -U app -d orderdb < database_schema.sql
```

รัน API service:

```bash
go run ./cmd/api
```

รัน Worker service อีก terminal:

```bash
go run ./cmd/worker
```

## การทดสอบ API

ตรวจ health check:

```bash
curl http://localhost:8080/api/v1/health
```

สร้าง order:

```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customer_name": "Somchai",
    "product_name": "Keyboard",
    "quantity": 2,
    "price": 1500
  }'
```

ตัวอย่าง response โดยรวม:

```json
{
  "success": true,
  "message": "order created",
  "data": {
    "id": "order-id",
    "customer_name": "Somchai",
    "product_name": "Keyboard",
    "quantity": 2,
    "price": 1500,
    "total_amount": 3000,
    "status": "PENDING"
  }
}
```

นำ `id` จาก response ไปตรวจ order:

```bash
curl http://localhost:8080/api/v1/orders/<order_id>
```

ถ้า worker ทำงานอยู่ สถานะจะเปลี่ยนจาก `PENDING` เป็น `PROCESSING` และสุดท้ายเป็น `COMPLETED`

ตรวจ metrics:

```bash
curl http://localhost:8080/metrics
```

## RabbitMQ Retry และ DLQ

Worker ใช้ manual ack เพื่อควบคุมผลลัพธ์ของแต่ละ message

- ถ้าประมวลผลสำเร็จ worker จะ `Ack`
- ถ้า message เป็น JSON ไม่ถูกต้อง จะส่งเข้า `order.dlq.queue`
- ถ้า process order ล้มเหลว จะเพิ่ม header `x-retry-count`
- ถ้า retry ยังไม่เกิน `MAX_RETRY` จะส่งเข้า `order.retry.queue`
- retry queue มี TTL ตาม `RETRY_TTL_MS`
- เมื่อ TTL หมด message จะถูกส่งกลับไป queue หลัก
- ถ้า retry เกิน `MAX_RETRY` จะส่งเข้า `order.dlq.queue`

หมายเหตุ: ใน consumer ปัจจุบัน retry queue และ DLQ ยังใช้ชื่อคงที่ `order.retry.queue` และ `order.dlq.queue` ถึงแม้จะมี config `ORDER_RETRY_QUEUE_NAME` และ `ORDER_DLQ_NAME` เตรียมไว้แล้ว

## Monitoring

API expose Prometheus metrics ที่:

```text
http://localhost:8080/metrics
```

Metrics สำคัญ:

- `orders_created_total`
- `orders_completed_total`
- `orders_failed_total`
- `http_request_duration_seconds`
- `order_processing_duration_seconds`

Prometheus config อยู่ที่ `prometheus.yml` และ scrape 2 target:

- API metrics: `host.docker.internal:8080/metrics`
- RabbitMQ exporter: `rabbitmq-exporter:9419`

เมื่อตั้ง Grafana data source ให้ใช้ URL นี้จากใน network ของ Docker Compose:

```text
http://prometheus:9090
```

ตัวอย่าง PromQL:

```promql
orders_created_total
orders_completed_total
orders_failed_total
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
histogram_quantile(0.95, rate(order_processing_duration_seconds_bucket[5m]))
```

## การ Build

Build API:

```bash
go build -o bin/api ./cmd/api
```

Build Worker:

```bash
go build -o bin/worker ./cmd/worker
```

รัน binary บน macOS/Linux:

```bash
./bin/api
./bin/worker
```

รัน binary บน Windows:

```powershell
.\bin\api.exe
.\bin\worker.exe
```

ตรวจ compile ทุก package:

```bash
go test ./...
```

## แนวทาง Deploy

ระบบนี้ควร deploy เป็นอย่างน้อย 2 service แยกกัน:

- `order-api` สำหรับ HTTP API
- `order-worker` สำหรับ background consumer

และต้องเตรียม external services:

- PostgreSQL
- RabbitMQ
- Prometheus/Grafana ถ้าต้องการ monitoring ใน environment นั้น

ขั้นตอน deploy โดยรวม:

1. Provision PostgreSQL
2. สร้าง database สำหรับระบบ
3. รัน `database_schema.sql` เพื่อสร้างตาราง `orders`
4. Provision RabbitMQ
5. ตั้งค่า `RABBITMQ_URL`
6. Deploy API service พร้อม environment variables
7. Deploy Worker service พร้อม environment variables ชุดเดียวกัน
8. ตรวจ `GET /api/v1/health`
9. สร้าง order ผ่าน API แล้วตรวจว่า worker เปลี่ยนสถานะเป็น `COMPLETED`
10. ตั้ง Prometheus ให้ scrape `/metrics` ของ API และ RabbitMQ exporter ถ้าใช้งาน monitoring

ตัวอย่าง environment variables สำหรับ production:

```env
APP_ENV=production
APP_PORT=8080

DB_HOST=<postgres-host>
DB_PORT=5432
DB_USER=<postgres-user>
DB_PASSWORD=<postgres-password>
DB_NAME=<postgres-database>

RABBITMQ_URL=amqp://<user>:<password>@<rabbitmq-host>:5672/
ORDER_QUEUE_NAME=order.created.queue
ORDER_ROUTING_KEY=order.created
WORKER_CONCURRENCY=1
ORDER_RETRY_QUEUE_NAME=order.retry.queue
ORDER_DLQ_NAME=order.dlq.queue
MAX_RETRY=3
RETRY_TTL_MS=10000
PREFETCH_COUNT=1
```

ข้อควรระวังสำหรับ production:

- API และ Worker ต้องชี้ไป PostgreSQL และ RabbitMQ ชุดเดียวกัน
- ต้องสร้าง schema ก่อนเปิดรับ request จริง
- ถ้า platform กำหนด port ผ่าน environment variable ให้ map เข้ากับ `APP_PORT`
- ห้ามใช้ credential default `guest/guest`
- ควรแยก RabbitMQ user, virtual host และ permission ตาม environment
- ควรเปิด TLS/SSL สำหรับ database และ broker ตามความสามารถของ platform
- ควรมี migration tool แทนการรัน SQL ด้วยมือ

