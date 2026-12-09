# Bookin Postman checks

Import `bookin.smoke.postman_collection.json` into Postman, or run it from the
repository root with Postman CLI:

```powershell
postman collection run postman/bookin.smoke.postman_collection.json -i 'Smoke and validation' --reporters 'cli,json' --reporter-json-export postman/smoke-results.json --timeout-request 10000 --no-report-events
```

The API must be running. The collection defaults to `http://localhost:8080`;
override it with `--env-var 'baseUrl=http://localhost:8081'` when needed.

The **Smoke and validation** folder's 26 requests check house listing and its legacy alias, availability for
different guest counts, invalid dates and guest counts, and rejected reservation
payloads. Assertions check HTTP status, JSON responses, capacity bounds, error
messages, and unchanged availability after rejected reservations.

## Booking lifecycle

Re-import the updated file into Postman. Its display name is **Bookin - API checks**.
Select **Booking lifecycle - creates reservations** and run all 12 requests in
their saved order, with one iteration. This folder creates **three confirmed
reservations** using a fictional phone number: one standard stay, one big stay,
and a second big stay starting on the first stay's checkout date.

The checks cover `201 Created` response fields, assigned house type and capacity,
decreased availability, `409 Conflict` when the only big house is occupied,
unchanged availability after rejection, and adjacent stays in the same house.

Use a dedicated test database with four standard houses of capacity 4 and one big
house of capacity 8. The initial requests check inventory and an empty date window;
they stop the collection runner if these prerequisites fail. Inventory must remain
stable during the run. Configure these collection variables (or environment
overrides):

| Variable | Default |
| --- | --- |
| `bookingCheckIn` | `2099-12-20` |
| `bookingCheckOut` | `2099-12-23` |
| `adjacentCheckOut` | `2099-12-26` |

```powershell
postman collection run postman/bookin.smoke.postman_collection.json -i 'Booking lifecycle - creates reservations' --reporters 'cli,json' --reporter-json-export postman/booking-results.json --timeout-request 10000 --no-report-events
```

There is no public cancellation endpoint, so these reservations remain in the database.
Before rerunning, choose a fresh window by changing all three dates, or reset your
dedicated test database. Created records are saved in the collection variables
`standardTestReservation`, `bigTestReservation`, and `adjacentTestReservation`.
Run the folder together: later assertions depend on earlier responses. Running
the entire collection also runs this folder and creates reservations.

Cancellation and concurrent booking attempts are not covered. The smoke folder
continues to use December 10–13, 2099 and does not create valid reservations.

## Admin authorization

Re-import the collection and run the **Admin authorization** folder in order.
Set `ADMIN_LOGIN` and `ADMIN_PASSWORD` in a local Postman environment; the
collection contains blank defaults only, and Postman does not load the project's
`.env` file. Clear Postman's cookie jar for the API host before running so the
unauthenticated requests start without a session.

The 13 requests check unauthenticated create/delete requests on both route
prefixes, reject incorrect credentials, verify that valid credentials set the
HttpOnly session cookie, list reservations, close and reopen a house, create and
cancel an admin reservation, and delete the test house. The folder creates and
removes one standard house, leaves a cancelled reservation and a seven-day
session record in the database, so use a dedicated test database.

For Postman CLI, pass a local environment file that contains the credentials:

```powershell
postman collection run postman/bookin.smoke.postman_collection.json -i 'Admin authorization' -e 'PATH_TO_PRIVATE_POSTMAN_ENVIRONMENT' --timeout-request 10000 --no-report-events
```

The original smoke run with Postman CLI 1.96.0 passed 26 requests and 79 assertions,
with exit code 0. `smoke-results.json` contains that run's report. The booking
lifecycle and admin authorization folders have not been run against the live API.
