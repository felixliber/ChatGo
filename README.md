# ChatGo

A Go-based real-time chat server supporting private messaging and group chat, built with Gin, WebSocket, MySQL, and Redis.

## Features

- User registration and login with JWT authentication
- Real-time private messaging via WebSocket
- Offline message persistence and automatic delivery on reconnect
- Group chat: create, join, leave, list members, fetch history
- Async message persistence via Redis queue + batch worker
- Snowflake ID generation for distributed-safe message IDs

## Tech Stack

| Layer | Library |
|---|---|
| Web Framework | [Gin](https://github.com/gin-gonic/gin) |
| WebSocket | [gorilla/websocket](https://github.com/gorilla/websocket) |
| ORM | [GORM](https://gorm.io) + MySQL driver |
| Cache / Queue | [go-redis/v9](https://github.com/redis/go-redis) |
| Config | [Viper](https://github.com/spf13/viper) |
| JWT | [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt) |
| ID Generation | [bwmarrin/snowflake](https://github.com/bwmarrin/snowflake) |

## Prerequisites

- Go 1.21+
- MySQL 8.0+
- Redis 6.0+

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/your-username/ChatGo.git
cd ChatGo
```

### 2. Install dependencies

```bash
go mod tidy
```

### 3. Configure

Copy the example config and fill in your credentials:

```bash
cp config.yaml.example config.yaml
```

Edit `config.yaml`:

```yaml
database:
  host: localhost
  port: 3306
  user: root
  password: "your-password"
  dbname: chatgo

server:
  port: 8080

jwt:
  secret: "your-secret"
  expire_hours: 168

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
```

> The database schema is created automatically via GORM `AutoMigrate` on startup — no SQL scripts needed.

### 4. Run

```bash
go run main.go
```

### 5. Build

```bash
go build -o chatgo main.go
./chatgo
```

## API Reference

### Public Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/register` | Register a new user |
| POST | `/api/v1/login` | Login, returns JWT token |
| GET | `/api/v1/ws?token=<jwt>` | Connect via WebSocket |

### Authenticated Endpoints

All requests require `Authorization: Bearer <token>` header.

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/group/create` | Create a group |
| POST | `/api/v1/group/join` | Join a group |
| POST | `/api/v1/group/leave` | Leave a group |
| GET | `/api/v1/group/members?group_id=1` | List group members |
| GET | `/api/v1/group/messages?group_id=1&last_id=0` | Fetch group messages (paginated) |

### WebSocket Message Format

Send and receive JSON messages over the WebSocket connection:

```json
{
  "to":      123,
  "content": "Hello!"
}
```

Received messages include a `from` field with the sender's user ID.

## Architecture

```
.
├── config/         # Viper config loader, DB and Redis init
├── dao/            # Data access layer (GORM + Redis)
├── dto/            # Request / response structs
├── handler/        # Gin HTTP handlers
├── model/          # GORM models
├── router/         # Route registration
├── service/        # Business logic
├── util/           # JWT, bcrypt, Snowflake helpers
├── worker/         # Async message persistence worker
├── ws/             # WebSocket hub (online connection registry)
├── test/           # Integration tests + test.html manual client
└── main.go
```

### Message Flow (Private Chat)

1. Client connects: `GET /api/v1/ws?token=<jwt>`
2. Server validates JWT and registers the connection in `ws.GlobalHub`
3. Server pushes any unread offline messages to the client
4. Outgoing message → pushed to Redis queue → `MessageWorker` batch-writes to MySQL
5. If recipient is online, message is forwarded immediately via WebSocket

### Group Chat

Group messages are fetched via HTTP polling using cursor-based pagination (`last_id`). Clients call `GET /api/v1/group/messages` periodically to retrieve new messages.

## Manual Testing

Open `test/test.html` in a browser after starting the server for a UI that covers all endpoints.

## License

MIT
