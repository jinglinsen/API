# new-api

An AI API gateway/proxy built with Go, developed by **QuantumNous**. This project aggregates 40+ upstream AI providers (OpenAI, Claude, Gemini, Azure, AWS Bedrock, etc.) behind a unified API, complete with user management, billing, rate limiting, and an admin dashboard.

## 🌟 Features

- **Multi-Provider Support**: Aggregates 40+ upstream AI providers including OpenAI, Claude, Gemini, Azure, AWS Bedrock, and more.
- **Unified API**: Simplifies integration into your existing applications by abstracting different model interfaces.
- **Admin Dashboard**: Visual insights, user management, and fine-grained billing configuration.
- **Billing & Rate Limiting**: Token-level billing and rate-limiting rules tailored by user/group.
- **Authentication**: Supports multiple auth types: JWT, WebAuthn/Passkeys, and OAuth (GitHub, Discord, OIDC, etc.).
- **Multi-Database Support**: fully compatible with SQLite, MySQL (>= 5.7.8), and PostgreSQL (>= 9.6).
- **Internationalization (i18n)**: 
  - Backend: English & Chinese.
  - Frontend: Chinese (fallback), English, French, Russian, Japanese, Vietnamese.

## 🛠 Tech Stack

- **Backend**: Go 1.22+, Gin web framework, GORM v2 ORM
- **Frontend**: React 18, Vite, Semi Design UI (@douyinfe/semi-ui)
- **Databases**: SQLite, MySQL, PostgreSQL
- **Cache**: Redis (go-redis) + In-memory cache
- **Frontend Package Manager**: Bun

## 🚀 Quick Start (Docker)

The easiest way to get started is by using Docker Compose. A pre-configured `docker-compose.yml` is provided in the repository.

1. Ensure you have Docker and Docker Compose installed.
2. Run the application:
   ```bash
   docker-compose up -d
   ```
3. Access the dashboard at `http://localhost:3000`.

> **Note**: Be sure to change the default passwords in `docker-compose.yml` before deploying to a production environment.

## 🏗 Development

### Backend
1. Clone the repository.
2. Install Go dependencies:
   ```bash
   go mod download
   ```
3. Run the application:
   ```bash
   go run main.go
   ```

### Frontend
Use `bun` as the preferred package manager.
```bash
cd web
bun install
bun run dev
```

## 📄 License & Attribution

This project is created and maintained by **QuantumNous**.
All project-specific identity information and identity metadata are strictly protected. See `LICENSE` for more details.
