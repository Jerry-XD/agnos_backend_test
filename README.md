# Agnos Backend Test API

A middleware service that lets hospital staff look up and search patient
information sourced from Hospital Information Systems (HIS). Staff are scoped to
a single hospital and can only search patients belonging to that hospital.

Built on a clean, testable layered architecture: no globals in the request
path, explicit dependency injection, reflection-free handlers, and
unit-testable services.

## Stack

Go · Gin · PostgreSQL · [sql-migrate](https://github.com/rubenv/sql-migrate) · Docker · Nginx

## Quick start (Docker)

```bash
docker compose up --build
```

Compose runs, in order: PostgreSQL → migrations → seed (hospitals + sample
staff/patients) → API, exposed through Nginx on **http://localhost:8080**.
Everything is ready to use; the seeded `alice` account works immediately.

```bash
# 1) log in with a seeded account -> returns { "token": "..." }
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/staff/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"secret1","hospital":"hospital-a"}' | jq -r .token)

# (or create your own staff — the hospital must already exist)
curl -X POST http://localhost:8080/api/v1/staff/create \
  -H 'Content-Type: application/json' \
  -d '{"username":"carol","password":"secret1","hospital":"hospital-a"}'

# 2) look a patient up in the HIS by national/passport id (public, mock data)
curl http://localhost:8080/api/v1/his/patients/1103700000001

# 3) search stored patients (scoped to the staff's hospital)
curl "http://localhost:8080/api/v1/patient/search?last_name=smith" \
  -H "Authorization: Bearer $TOKEN"
```

## API

Base path: `/api/v1`. All patient routes require `Authorization: Bearer <token>`.

| Method | Path                   | Auth | Description |
|--------|------------------------|------|-------------|
| POST   | `/staff/create`        | no   | Create a staff member (`username`, `password`, `hospital`). |
| POST   | `/staff/login`         | no   | Log in (`username`, `password`, `hospital`) → JWT token. |
| GET    | `/his/patients/:id`    | no   | Look a patient up in the HIS by national/passport id. Public. Backed by 3 mock records until the real HIS is wired. |
| GET    | `/patient/search`      | yes  | Search stored patients in the staff's hospital. All query params optional: `national_id`, `passport_id`, `first_name`, `middle_name`, `last_name`, `date_of_birth`, `phone_number`, `email`. |
| GET    | `/api/health_check`    | no   | Liveness + DB status. |

**Search matching:** ids / email / phone / date-of-birth match exactly; names
match partially and case-insensitively against either the Thai or English name.
Results are always filtered to the logged-in staff's hospital.

## Seed data

`--seed` (or `make seed`) inserts hospitals (with **fixed ids**) plus sample
staff and patients — see [internal/app/seed.go](internal/app/seed.go). All staff
passwords are `secret1`.

| hospital id | code       |     | username | password | hospital   |
|-------------|------------|-----|----------|----------|------------|
| 1           | hospital-a |     | alice    | secret1  | hospital-a |
| 2           | hospital-b |     | bob      | secret1  | hospital-b |

Patients: 3 in `hospital-a` (two with last name "Smith", one Thai/English
record) and 1 in `hospital-b` — so logging in as `alice` and searching
`{"last_name":"smith"}` returns two patients, and the `hospital-b` patient is
never visible to `alice`.

## Data model

**hospitals** — `id`, `code` (unique), `name`, timestamps. Reference table;
staff and patients belong to exactly one hospital via `hospital_id`.

**staffs** — `id`, `hospital_id` (FK → hospitals), `username`, `password`
(bcrypt), timestamps. `(hospital_id, username)` is unique, so the same username
can exist at different hospitals.

**patients** — `hospital_id` (FK → hospitals) plus the HIS record: names (th/en),
`date_of_birth`, `patient_hn`, `national_id`, `passport_id`, `phone_number`,
`email`, `gender`. `(hospital_id, patient_hn)` is unique and used for upserts.

Staff/patient searches are scoped by `hospital_id` from the JWT, so a staff
member only ever sees patients in their own hospital.

Schema lives in plain SQL under [`migrations/`](migrations) — applied with
sql-migrate, not ORM auto-migration.

## HIS integration

Upstream: `GET https://hospital-a.api.co.th/patient/search/{id}`. The middleware
exposes this as the public `GET /his/patients/:id`. The client lives behind an
`HISClient` interface ([internal/pkg/patient/his.go](internal/pkg/patient/his.go)):

- **`mockHISClient`** ([his_mock.go](internal/pkg/patient/his_mock.go)) — 3 canned
  records; **used by the app now** since the real HIS isn't live yet.
- **`httpHISClient`** — the real client (base URL from
  [`his.hospital_a_base_url`](configs/config.yaml)); swap it in `internal/app/app.go`
  when the upstream is available.

## Architecture

```
main.go                         load config → build app → run / migrate
configs/config.yaml             non-secret defaults (secrets via env)
migrations/                     plain-SQL migrations (sql-migrate)
deploy/nginx.conf               reverse proxy
docker-compose.yml              db + migrate + app + nginx
internal/
  app/                          composition root: DI wiring, lifecycle
  core/
    config/                     typed config, env override, validation
    apperror/                   typed error + locale-aware messages
    appcontext/                 request wrapper: bind/validate, JWT claims
    database/                   postgres connection (injected)
  handlers/
    render/                     json + error rendering
    middlewares/                logger, language, auth (JWT)
  models/                       shared types (Model, Page, Message)
  repositories/                 base repository (db injected)
  pkg/
    hospital/                   hospital reference model + lookup
    staff/                      /staff/create, /staff/login
    patient/                    /his/patients/:id (public) + /patient/search + HIS client
    healthcheck/                /health_check
```

Dependency flow (one way, interfaces injected — hence testable):

```
endpoint (gin.HandlerFunc) → Service (interface) → Repository / HISClient (interfaces) → *gorm.DB / HTTP
```

## Tests

Unit tests cover each API with positive and negative cases (validation, auth,
not-found, duplicates, wrong password, hospital scoping) using mock
repositories and a mock HIS client — no database required.

```bash
go test ./...          # or: make test
```

## Running without Docker

```bash
cp .env.example .env          # set DB creds + JWT secret
set -a; . ./.env; set +a
make migrate                  # apply SQL migrations
make seed                     # load hospitals (required) + sample data
make run                      # start on :8010
```

Migrations can also be run with the sql-migrate CLI via
[dbconfig.yml](dbconfig.yml): `make migrate-status`, `sql-migrate up -env=local`.

## Configuration

Non-secret defaults live in `configs/config.yaml`; override anything with
`AGNOS_`-prefixed env vars (nested keys use underscores):

| Key                       | Env var                          |
|---------------------------|----------------------------------|
| `database.password`       | `AGNOS_DATABASE_PASSWORD`        |
| `jwt.secret`              | `AGNOS_JWT_SECRET`               |
| `his.hospital_a_base_url` | `AGNOS_HIS_HOSPITAL_A_BASE_URL`  |

If `jwt.secret` is unset, an ephemeral one is generated at boot (dev only).
