# Payment Dashboard — Full Stack Take Home Assignment

Internal dashboard for monitoring incoming payments, built with **Go** (backend) and **React + TypeScript** (frontend). API contract is defined in [`openapi.yaml`](./openapi.yaml) at the repository root.

> **Note:** The official boilerplate repository (`durianpay/fullstack-boilerplate`) was unavailable at implementation time. This project implements the assignment specification from scratch while matching the required API structure and deliverables.

## Project Structure

```
.
├── backend/          # Go REST API (auth, payments, SQLite)
├── frontend/         # React dashboard (login, protected routes, payments table)
├── openapi.yaml      # OpenAPI v3 specification
├── Makefile          # Common development commands
├── docker-compose.yml
└── README.md
```

## Prerequisites

- **Go** 1.21+
- **Node.js** 20+
- **npm** 9+
- **Make** (optional, for convenience commands)
- **Docker & Docker Compose** (optional, for containerized setup)

## Quick Start (Local Development)

### 1. Install dependencies

```bash
make install
# or manually:
cd backend && go mod download
cd frontend && npm install
```

### 2. Configure frontend environment

```bash
cp frontend/.env.example frontend/.env
```

Default API URL: `http://localhost:8080`

### 3. Start the backend

```bash
make backend
# Server listens on http://localhost:8080
```

On first run, the backend automatically:
- Runs SQLite migrations
- Seeds demo users and 50 sample payments

### 4. Start the frontend (separate terminal)

```bash
make frontend
# Dashboard available at http://localhost:5173
```

### 5. Login

| Email | Password | Role |
|-------|----------|------|
| `cs@durianpay.id` | `password123` | `cs` |
| `ops@durianpay.id` | `password123` | `operation` |

## Docker Compose

```bash
make docker-up
```

- Backend: http://localhost:8080
- Frontend: http://localhost:3000

```bash
make docker-down
```

## Build for Production

```bash
make build
```

- Backend binary: `backend/bin/server`
- Frontend static assets: `frontend/dist/`

Frontend production build:

```bash
cd frontend
npm run generate:api
npm run build
npm run preview
```

## API Endpoints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/dashboard/v1/auth/login` | No | Login with email/password, returns JWT + role |
| GET | `/dashboard/v1/payments` | Bearer JWT | List all payments with summary |
| GET | `/dashboard/v1/payments?status=<status>` | Bearer JWT | Filter by `completed`, `processing`, or `failed` |
| GET | `/health` | No | Health check |

Full specification: [`openapi.yaml`](./openapi.yaml)

## Seed Data

The backend seeds on startup when tables are empty:

- **Users:** 2 demo accounts (CS and Operation roles)
- **Payments:** 50 records with mixed statuses (`completed`, `processing`, `failed`)

To reset data, delete the SQLite file and restart the backend:

```bash
rm -rf backend/data/payments.db
make backend
```

## Frontend Features

- **Login page** — email/password form, JWT + role stored in Zustand (persisted)
- **Protected dashboard** — redirect to login when unauthenticated
- **Payments table** — Payment ID, Merchant Name, Date, Amount, Status
- **Summary widget** — total + breakdown by status
- **Status filter** — query API with `?status=` parameter
- **OpenAPI integration** — types generated via `openapi-typescript`, HTTP client via `openapi-fetch`

### Regenerate API types after OpenAPI changes

```bash
cd frontend
npm run generate:api
```

## Testing

```bash
make test
```

### Backend testing strategy

Unit tests cover critical business logic without requiring a running server:

- **JWT service** — token generation and validation
- **Auth service** — successful login and invalid credentials (uses in-memory SQLite)
- **Payment summary builder** — aggregation logic

Run backend tests only:

```bash
cd backend && go test ./... -v
```

### Frontend testing strategy

Component and utility tests use **Vitest** + **Testing Library**:

- **Format utilities** — currency, date, and status label formatting
- **PaymentSummary widget** — renders counts and loading skeleton state

Run frontend tests only:

```bash
cd frontend && npm test
```

## Tech Stack

| Layer | Technology |
|-------|------------|
| Backend | Go 1.21, chi router, JWT, SQLite (pure Go driver) |
| Frontend | React 19, TypeScript, Vite, React Router, Zustand |
| API Contract | OpenAPI 3.0 (`openapi-typescript` + `openapi-fetch`) |
| Persistence | SQLite (file-based, seeded on startup) |

## Environment Variables

### Backend

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP server port |
| `DB_PATH` | `./data/payments.db` | SQLite database path |
| `JWT_SECRET` | `dev-secret-change-in-production` | JWT signing secret |

### Frontend

| Variable | Default | Description |
|----------|---------|-------------|
| `VITE_API_BASE_URL` | `http://localhost:8080` | Backend API base URL |

## Linting

```bash
cd frontend && npm run lint
cd backend && go vet ./...
```

## License

This project was created as a take-home assignment submission.
