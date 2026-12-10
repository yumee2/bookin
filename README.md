# Bookin

Go API for a property with four small houses (`standard`, capacity 4 each) and
one big house (`big`, capacity 8). Each reservation is assigned to an individual
house. Guests choose a type; the server chooses a house that is free for their
entire stay.

## Setup

1. Provide PostgreSQL and create a database for the application.
2. Copy `.env.example` to `.env` and set `DATABASE_URL` to your own connection
   string. `.env` is ignored by Git.
3. Keep `PROPERTY_TIMEZONE=Asia/Barnaul` for this property. The application embeds
   timezone data, so it also works on hosts without an installed timezone database.
4. For an empty house inventory, run `go run ./cmd/seed` once. It creates four
   `standard` houses with capacity 4 and one `big` house with capacity 8.
   If any houses already exist, the command refuses to change them; inspect and
   configure existing inventory instead of running the seed again.
5. Run `go run ./cmd/api` from the repository root. The default address is `:8080`.

Both commands load `.env` without overriding existing environment variables.
They apply GORM model migrations and the embedded SQL in `migrations/`.
The database must support the `btree_gist` extension; the migration installs it
if absent. If the application role lacks permission, have the database owner run
`CREATE EXTENSION IF NOT EXISTS btree_gist;` first.

For existing databases, the expected tables are `houses` and `reservations`.
The overlap migration fails if existing confirmed/pending reservations overlap
for a house. Resolve those records before restarting; migration never cancels or
deletes reservations. Startup errors are reported rather than running without
the constraint. Schema migration is transactional and repeatable.

## Architecture

Bookin is a single-process Go application organized with hexagonal boundaries:

- `cmd/` contains the API and seed entry points and wires dependencies.
- `internal/domain/` contains business types and domain errors.
- `internal/application/` contains use cases and the repository ports they need.
- `internal/adapters/httpapi/` translates HTTP requests and responses to use cases.
- `internal/adapters/postgres/` implements repository ports and owns GORM models,
  database setup, and PostgreSQL-specific behavior.
- `internal/config/` loads environment configuration; `migrations/` holds SQL
  migrations applied by the PostgreSQL adapter.

The application layer depends on domain types and interfaces. HTTP and
PostgreSQL adapters depend inward on those interfaces and types. `cmd/api` is
the composition root that connects the adapters to the application services.

## Booking rules

- Input dates use `YYYY-MM-DD` and represent calendar dates at the property.
  Check-in must be today or later in `PROPERTY_TIMEZONE`; check-out must be later
  than check-in. Audit timestamps in reservation responses use UTC.
- Stays include check-in and exclude check-out (`[check_in, check_out)`). A house
  can have a departure and an arrival on the same date.
- The guest count must be positive and fit the selected house's actual capacity.
  A request for `standard` does not automatically upgrade to `big`.
- New reservations are `confirmed`. Existing `pending` reservations also block
  dates. `cancelled` reservations do not block dates and remain in the database.
  Pending expiration, confirmation and guest cancellation endpoints are not part
  of this initial flow.
- Availability counts houses that are free for the whole stay, not the number
  of free houses on each individual night. It is a snapshot, not a hold.
- Creation locks each candidate house in a PostgreSQL transaction, then checks
  overlaps and inserts. A partial exclusion constraint also rejects overlapping
  confirmed/pending reservations for the same house, including direct database
  writes. On a conflict, allocation tries the next suitable house.
- House selection and reservation status are server-controlled. Client-supplied
  `house_id` or `status` fields do not affect creation.

## API

### Check availability

```http
GET /api/v1/availability?check_in=2099-12-10&check_out=2099-12-13&guests=4
```

Example response for an empty reservation calendar:

```json
{"standard":4,"big":1}
```

All three query parameters are required. With 5 through 8 guests, only `big`
houses qualify; with more than 8 guests, this inventory returns zero for both
types. Invalid dates or guest counts return `400`.

### Create a reservation

```http
POST /api/v1/reservations
Content-Type: application/json

{
  "house_type": "standard",
  "check_in": "2099-12-10",
  "check_out": "2099-12-13",
  "guest_count": 4,
  "guest_phone_number": "+15555550123"
}
```

Example `201 Created` response (IDs and timestamps vary):

```json
{
  "id": 1,
  "house_id": 1,
  "check_in": "2099-12-10",
  "check_out": "2099-12-13",
  "guest_count": 4,
  "guest_phone_number": "+15555550123",
  "status": "confirmed",
  "created_at": "2099-12-01T10:00:00Z",
  "updated_at": "2099-12-01T10:00:00Z"
}
```

`guest_phone_number` is required, trimmed, and limited to 32 characters. This
does not verify ownership of the phone number.

Errors use `{"error":"..."}` with these statuses:

| Status | Meaning |
| --- | --- |
| `400` | Invalid type, dates, guest count, phone, or JSON |
| `409` | No house of that type fits the guest count and is free for the stay |
| `500` | Unexpected storage error; database details are not exposed |

### Houses and access

House reads at `/api/v1/houses` are public. House creation, deletion, and
open/close actions use `/api/v1/houses` and require an admin session. The former
unversioned `/houses` routes have been removed. House creation accepts
`{"type":"standard","capacity":4}` or `{"type":"big","capacity":8}`.
New houses are open by default. Closed houses do not appear in availability and
cannot receive reservations. A house with pending or confirmed reservations
cannot be closed; a house with any reservation history cannot be deleted.

Admin reservation routes are under `/api/v1/admin/reservations`. Creating one
uses the regular reservation payload and allocation rules, and immediately
creates it as `confirmed`. `POST /api/v1/admin/reservations/:id/cancel` cancels
a pending or confirmed reservation. Other state transitions return `409 Conflict`;
missing reservations return `404 Not Found`.

`GET /api/v1/admin/reservations` lists reservations, including guest phone
numbers, and requires an admin session. Optional filters are `status` (`confirmed`,
`pending`, or `cancelled`), `house_id`, `from`, and `to`. The date filters select
reservations whose stay overlaps `[from, to)`; either date may be omitted. Results
are ordered by check-in date and then ID. `limit` defaults to 50 and may be from
1 to 100; `offset` defaults to 0.

The response contains `reservations`, `total`, `limit`, and `offset`. Each
reservation has the same fields as a reservation creation response.

Admin house routes include `POST /api/v1/houses`, `DELETE /api/v1/houses/:id`,
`POST /api/v1/houses/:id/close`, and `POST /api/v1/houses/:id/open`. House
deletion is restricted by reservation history so historical reservations remain
attached to their original house.

Create an admin session with the configured `ADMIN_LOGIN` and `ADMIN_PASSWORD`:

```http
POST /api/v1/admin/session
Content-Type: application/json

{"login":"admin","password":"your-admin-password"}
```

Successful login returns `204 No Content` and sets the `admin_session` HttpOnly,
SameSite=Strict cookie for seven days. The cookie is marked Secure when the API
receives the request over TLS. Missing, invalid, expired, or revoked sessions
receive `401`. Availability and public reservation creation remain unauthenticated.
There are no public reservation listing, lookup, or cancellation routes that
could expose another guest's information. SQL logs use parameterized queries to
avoid logging guest phone numbers.

## Verification

```powershell
go build ./...
go test ./...
go vet ./...
```

`go test ./...` runs the tests currently checked into the repository. There are
not yet PostgreSQL integration tests for the adapter.
