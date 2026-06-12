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

If port 8080 is already in use on your machine:

```bash
# Terminal 1
cd backend && PORT=8088 go run ./cmd/server

# frontend/.env
VITE_API_BASE_URL=http://localhost:8088
```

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

## Application Flow (End-to-End)

This section describes the complete flow from login to viewing/exporting payment data.

### High-level architecture

```
┌─────────────┐     REST API (OpenAPI)      ┌─────────────┐     SQL      ┌─────────────┐
│   React     │  ◄────────────────────────► │   Go API    │ ◄──────────► │   SQLite    │
│  Frontend   │   JWT Bearer authentication │   Backend   │              │  (payments) │
└─────────────┘                             └─────────────┘              └─────────────┘
```

### 1. Login flow

```
User opens /login
       │
       ▼
Enters email + password
       │
       ▼
Frontend POST /dashboard/v1/auth/login  (openapi-fetch)
       │
       ▼
Backend validates credentials (bcrypt) against SQLite users table
       │
       ├── Invalid → 401 { "error": "invalid credentials" }
       │
       └── Valid → 200 { "token": "<JWT>", "role": "cs" | "operation" }
                │
                ▼
       Zustand authStore saves token + role (persisted to localStorage)
                │
                ▼
       React Router redirects to /dashboard
```

**Files involved:**
- `frontend/src/pages/LoginPage.tsx` — login form & API call
- `frontend/src/store/authStore.ts` — client state (token, role)
- `backend/internal/service/auth.go` — credential validation
- `backend/internal/auth/jwt.go` — JWT generation

### 2. Protected route flow

```
User navigates to /dashboard
       │
       ▼
ProtectedRoute checks authStore.token
       │
       ├── No token → redirect to /login
       │
       └── Has token → render DashboardPage
```

**Files involved:**
- `frontend/src/components/ProtectedRoute.tsx`
- `frontend/src/App.tsx` — route definitions

### 3. Fetch payments flow

```
DashboardPage mounts
       │
       ▼
usePayments hook runs
       │
       ▼
GET /dashboard/v1/payments[?status=completed|processing|failed]
  Header: Authorization: Bearer <JWT>
       │
       ▼
Backend Auth middleware validates JWT
       │
       ├── Invalid/expired → 401
       │
       └── Valid → PaymentService queries SQLite
                │
                ▼
       200 { payments: [...], summary: { total, completed, processing, failed } }
                │
                ▼
       Frontend renders PaymentSummaryWidget + PaymentTable
```

**Files involved:**
- `frontend/src/hooks/usePayments.ts` — data fetching & filter state
- `frontend/src/components/PaymentSummary.tsx` — summary cards
- `frontend/src/components/PaymentTable.tsx` — payments table
- `frontend/src/components/StatusFilter.tsx` — status filter buttons
- `backend/internal/middleware/auth.go` — JWT guard
- `backend/internal/handler/payment.go` — list endpoint
- `backend/internal/repository/payment.go` — database queries

### 4. Filter by status flow

```
User clicks filter button (e.g. "Failed")
       │
       ▼
statusFilter state updates in usePayments
       │
       ▼
useEffect re-fetches: GET /dashboard/v1/payments?status=failed
       │
       ▼
Table shows filtered rows (summary still reflects all payments in DB)
```

### 5. Role-based access (CS vs Operation)

| Capability | CS (`cs@durianpay.id`) | Operation (`ops@durianpay.id`) |
|------------|------------------------|--------------------------------|
| Login & view dashboard | Yes | Yes |
| View payment table | Yes | Yes |
| View summary widget | Yes | Yes |
| Filter by status | Yes | Yes |
| Refresh data | Yes | Yes |
| **Export PDF** | **No** | **Yes** |
| Role badge in header | `CS` | `OPERATION` |

**Operation-only export flow:**

```
Operation user on /dashboard
       │
       ▼
"Export PDF" button visible (hidden for CS role)
       │
       ▼
User clicks Export PDF
       │
       ▼
Frontend generates PDF client-side (jsPDF) from current table data
  - Report title, timestamp, active filter
  - Summary counts
  - Payment rows (ID, merchant, date, amount, status)
       │
       ▼
Browser downloads payments-report-YYYY-MM-DD.pdf
```

**Files involved:**
- `frontend/src/utils/permissions.ts` — `canExportPdf(role)` check
- `frontend/src/utils/exportPaymentsPdf.ts` — PDF generation
- `frontend/src/pages/DashboardPage.tsx` — conditional Export button

### 6. Logout flow

```
User clicks Logout
       │
       ▼
authStore.clearAuth() — removes token + role
       │
       ▼
Redirect to /login
```

### Sequence diagram (login → dashboard → export)

```mermaid
sequenceDiagram
    actor User
    participant FE as React Frontend
    participant API as Go Backend
    participant DB as SQLite

    User->>FE: Submit login form
    FE->>API: POST /dashboard/v1/auth/login
    API->>DB: Find user by email
    DB-->>API: User record + password hash
    API-->>FE: JWT + role
    FE->>FE: Save token & role (Zustand)
    FE->>User: Redirect to /dashboard

    FE->>API: GET /dashboard/v1/payments (Bearer JWT)
    API->>API: Validate JWT
    API->>DB: SELECT payments + summary
    DB-->>API: Payment rows
    API-->>FE: payments + summary
    FE->>User: Render table & summary

    alt Operation role
        User->>FE: Click Export PDF
        FE->>FE: Generate PDF (jsPDF)
        FE->>User: Download .pdf file
    end
```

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
- **Role-based PDF export** — Operation users can export current payment data as PDF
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
- **Permissions** — `canExportPdf` allows only `operation` role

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
| PDF Export | jsPDF + jspdf-autotable (Operation role only) |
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
