# Pyramid × Pragma

An event operations platform for the [Pyramid of Tirana](https://pyramid.al): a public booking portal for customers and an admin panel staff use to run events from first inquiry to the day itself. Built with the Pragma team; internally it is called **Pyramid Backstage**.

**Live:** [piramida.pragma.ltd](https://piramida.pragma.ltd) (the front end loads, but the backend API is currently offline, so data and bookings do not work)

![Pyramid × Pragma: the public booking portal with the venue's floors and spaces](docs/screenshot.webp)

## Features

**Public portal**

- Browse floors and spaces with capacity, amenities, photos and documents, and pick a space on the venue floor plan
- Booking wizard with date and time-slot selection and a structured event application, in Albanian and English
- Track a request by reference number (`/track/:ref`), or register and follow requests from a customer dashboard
- Optional booking assistant chat backed by the DeepSeek API

**Admin panel**

- Dashboard with an occupancy grid, upcoming events, conflicts and pending actions
- Event requests as a kanban pipeline: confirm, assign spaces, build quotes, add notes, export to PDF and Excel
- Event detail with schedule, tasks, materials, assets and custom room layouts
- Spaces and floors editor: floor-plan regions, room shapes, timetables, media uploads and in-room asset layout
- Inventory: asset catalog, availability, material logistics calendar and deployments
- Users, roles and an audit log; live updates over WebSocket

Roles: `admin`, `event_manager`, `inventory_staff`, `customer`.

## Stack

- [Go](https://go.dev) 1.25 with Gin, pgx, JWT, gorilla/websocket, gofpdf and excelize
- [PostgreSQL 16](https://www.postgresql.org) (Docker for local development)
- [Vue 3](https://vuejs.org) with Vite, Pinia, Vue Router and vue-i18n (EN / SQ)
- DeepSeek API for the optional assistant

## Project structure

```
pragma/
├── backend/
│   ├── cmd/server/     # API server (runs DB migrations on start)
│   ├── cmd/seed/       # demo data: floors, spaces, assets, events, users
│   └── internal/       # handlers, db, inventory, pricing, ws, middleware, ai
├── frontend/src/       # Vue app: views, components, stores, locales
├── docker-compose.yml  # local PostgreSQL
└── run.sh              # starts DB, API and front end together
```

## Run locally

Requires Docker, Go 1.25+ and Node.js.

1. Create `backend/.env`. The local database from `docker-compose.yml` listens on `localhost:5433`; use the user, password and database name defined there.

   | Name | Purpose |
   |------|---------|
   | `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE` | PostgreSQL connection |
   | `SERVER_PORT` | API port (`8080` locally) |
   | `JWT_SECRET` | Signs auth tokens |
   | `CORS_ORIGIN` | Optional; only needed when the front end is served from another origin (the Vite dev server proxies `/api`) |
   | `DEEPSEEK_API_KEY` | Optional, enables the booking assistant |
   | `DEEPSEEK_CUSTOMER_MAX_TOKENS`, `AI_RATE_LIMIT_DISABLED` | Optional assistant tuning |
   | `APP_ENV` / `GIN_MODE` | Set to `production` / `release` in production |

   The front end optionally reads `VITE_APP_NAME` and `VITE_PUBLIC_URL`.

2. Install and start everything:

   ```sh
   cd frontend && npm install && cd ..
   ./run.sh   # PostgreSQL on :5433, API on :8080, front end on :5173
   ```

   The schema is created automatically when the API starts.

3. Load demo data (wipes the database first; prints demo logins when done):

   ```sh
   cd backend && go run ./cmd/seed -force
   ```

## Deploy

- **API:** `cd backend && go build -o server ./cmd/server`, run it next to a PostgreSQL database with the variables above and `APP_ENV=production`. Uploaded files are stored under `backend/uploads/` and served at `/api/uploads`.
- **Front end:** `cd frontend && npm run build` and serve `frontend/dist` from the same domain, with `/api` proxied to the API.

## License

No license file: all rights reserved.
