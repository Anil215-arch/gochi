# FastAPI to Go + chi: folder and file map

This guide compares the FastAPI layout shown in the `referral-system` screenshots with an idiomatic Go project using `net/http` and chi. It describes responsibilities and possible locations; it does not change the backend code.

## The main idea

FastAPI lets you organize Python modules in many ways, and `app/main.py` commonly creates the application and includes routers. Go has a convention that the executable starts under `cmd/<program>/main.go`, while reusable application code commonly lives under `internal/`.

These are conventions, not framework requirements. Chi is a router that uses Go's standard `http.Handler` and `http.HandlerFunc` interfaces. It does not require a special folder layout or a framework-specific context object.

```text
FastAPI project                         Go + chi project
referral-system/                        referral-system/
├── app/                                ├── cmd/api/main.go
│   ├── main.py                         ├── internal/
│   ├── api/                            │   ├── router/
│   ├── core/                           │   ├── handler/
│   ├── models/                         │   ├── service/
│   ├── schemas/                        │   ├── repository/
│   ├── services/                       │   ├── model/ or domain/
│   ├── validators/                     │   ├── config/
│   └── ...                             │   └── ...
├── tests/                              ├── internal/.../*_test.go
├── scripts/                            ├── scripts/ (or scripts in root)
├── uploads/                            ├── uploads/ (runtime data; often external)
├── .env                                ├── .env (local config; usually ignored)
└── pyproject.toml                      └── go.mod
```

## Why Go projects have `cmd/` and `internal/`

`cmd/` contains executable entry points. A project can have more than one program, for example `cmd/api/main.go` for the web API and `cmd/worker/main.go` for a background worker. Each `main.go` wires dependencies together and starts the program; it should generally contain little business logic.

`internal/` contains packages meant for this Go module's own use. Go prevents unrelated modules from importing packages beneath another module's `internal/` directory. It is a language-enforced boundary, not a special runtime folder.

Python does not enforce the same boundary: any importable package can generally be imported by other projects if it is on the Python path. In Go, put reusable libraries intended for outside modules in a top-level `pkg/` only when you actually want to support those imports. Most applications do not need `pkg/`.

## Map of the shown FastAPI project

| FastAPI path | Go + chi location | Role and generic example |
|---|---|---|
| `app/main.py` | `cmd/api/main.go` | Creates config, database, services, handlers, and router, then starts the HTTP server. Example: load settings, call `router.New(...)`, and pass it to `http.Server`. Keep core business rules elsewhere. |
| `app/api/v1/router.py` | `internal/router/router.go` or `internal/router/v1.go` | Connects URL paths to handlers and attaches route-level middleware. Example: `r.Get("/users/{id}", userHandler.Get)` and mount that router at `/api/v1`. |
| `app/api/v1/endpoints/*_api.py` | `internal/handler/<resource>.go` | Receives HTTP requests, reads path/query/body data, calls a service, and writes an HTTP response. Example: `CreateReferral(w, r)` decodes JSON, calls `referralService.Create`, then encodes JSON. |
| `app/api/v2/` | `internal/router/v2.go` and versioned handler packages if needed | Holds a second API version when its routes or behavior differ. Example: mount `/api/v2` with a new handler while keeping `/api/v1` available. Avoid copying all code if versions share behavior. |
| `app/core/config.py` | `internal/config/config.go` | Loads environment variables and app settings, validates required values, and provides typed configuration. Example: parse `PORT` and database URL once during startup. |
| `app/core/database.py` | `internal/database/` | Creates database pools, applies migrations, and owns database connection setup. Example: `database.Open(cfg)` returns a pool that is closed during shutdown. |
| `app/core/dependency.py` | Usually constructors in `cmd/api/main.go` plus package constructors such as `service.New(...)` | FastAPI dependencies inject objects into endpoint functions. In Go, explicit constructor arguments usually make this wiring visible. Example: create a repository, pass it to `service.New`, then pass the service to a handler constructor. |
| `app/core/lifespan.py` | Startup and shutdown in `cmd/api/main.go`, sometimes helpers in `internal/server/` | Opens resources at startup and closes them on shutdown. Example: start the HTTP server, respond to SIGINT, then call `http.Server.Shutdown(ctx)` and close the DB pool. |
| `app/core/exception_handler.py` | `internal/middleware/errors.go` or `internal/errs/` plus handler response logic | Converts application errors into consistent HTTP status codes and JSON bodies. Example: map a not-found domain error to `404` and a validation error to `400`. `net/http` handlers write errors explicitly; there is no global Echo-style error return by default. |
| `app/core/logging_middleware.py` | `internal/middleware/` | Wraps requests to log method, path, status, duration, and request ID. Example: a chi middleware records request details and calls `next.ServeHTTP`. |
| `app/core/access_control.py`, `security.py`, `user_role.py` | `internal/auth/`, `internal/middleware/`, and/or `internal/domain/` | Authentication verifies identity; authorization checks permissions or roles. Example: middleware reads a bearer token, stores a user identity in the request context, and a service checks whether that user may update a wallet. Keep policy logic in a clear auth/domain package. |
| `app/core/scheduler.py` | `internal/worker/`, `internal/job/`, or `cmd/worker/` | Defines scheduled/background work. Example: a worker periodically expires old referral codes. If it runs as a separate process, give it its own `cmd/worker/main.go`. |
| `app/models/` | `internal/model/` or `internal/domain/` | Represents business entities and persistence-facing records. Example: a `Referral` struct with ID, owner, status, and timestamps. Keep database-specific fields separate if their needs differ from the domain model. |
| `app/schemas/` | `internal/handler/dto/` or request/response types near each handler | Defines the shape of API input and output. Example: `CreateReferralRequest` has validated JSON fields; `ReferralResponse` is the public response. Go commonly uses structs with JSON tags rather than a separate schema framework. |
| `app/validators/` | `internal/validation/` or validation methods near request types | Checks input constraints beyond JSON decoding. Example: require a non-empty campaign code and ensure its length is within a limit. Basic decoding uses `json.Decoder`; custom validation is explicit. |
| `app/services/` | `internal/service/` or `internal/<feature>/` | Implements business use cases and coordinates repositories or external integrations. Example: a referral service checks eligibility, creates a referral record, and returns the result. It should not know about `http.ResponseWriter`. |
| `app/customer_support/` | `internal/customer_support/` or `internal/<feature>/customer_support/` | Groups feature-specific logic, APIs, services, and data access if this is a distinct business area. Example: support case operations can live in a feature package instead of scattering related code across generic folders. |
| `app/messaging/` | `internal/messaging/` or `internal/integration/` | Integrates with email, push, or message providers. Example: define a small `Sender` interface and implement it with a provider client. |
| `app/util/` | Prefer a focused package such as `internal/response/`, `internal/pagination/`, or `internal/id/` | Holds genuinely shared, cohesive helpers. Example: cursor pagination helpers used by several features. Avoid a large generic `util` package because unrelated behavior becomes hard to find. |
| `app/templates/` | `templates/` at project root, or embedded files in a Go package | Stores HTML or text templates. Example: email templates rendered with Go's `html/template`. Go's `embed` package can include templates in the binary. |
| `app/script/`, root `scripts/` | Root `scripts/` or `cmd/<task>/main.go` | Holds developer/operations scripts or one-off utilities. Example: a shell script runs local migrations; a maintained Go utility can be a separate command under `cmd/`. |
| `tests/`, `fcm_test/` | `*_test.go` files beside Go packages, plus optional integration test folders | Go tests normally live next to the package they test, with filenames ending in `_test.go`. Example: `internal/service/referral_test.go` tests service rules; `internal/handler/referral_test.go` tests HTTP behavior with `httptest`. |
| `uploads/` | External/object storage or configured runtime directory | Stores user-uploaded files. In production, prefer object storage or a mounted persistent volume rather than relying on files inside the compiled application directory. |
| `.env`, `.env.example` | `.env` locally and an example env file; config parsing in `internal/config/` | `.env` contains developer-specific values and should not be committed. The example file lists required variable names with safe placeholders. Production secrets should come from the deployment environment or secret manager. |
| `pyproject.toml`, `uv.lock` | `go.mod`, `go.sum` | `go.mod` declares the module path and direct/indirect Go dependencies. `go.sum` records dependency checksums. `go mod tidy` updates dependency metadata. |
| `.github/` | `.github/` | Holds repository automation such as CI workflows and issue templates. The convention is the same in Python and Go. |
| `md/` | `docs/` or `md/` | Holds project documentation. The folder name is a team convention; `docs/` is a common choice. |
| `.venv/`, `__pycache__/`, `.pytest_cache/`, `.ruff_cache/` | No direct source-code equivalent; Go build/module caches live outside the project | These are Python environments or generated caches. Go downloads modules to a shared cache and builds packages through `go build`; generated cache files should not be committed. |

## Example request flow in Go + chi

```text
HTTP request
  -> cmd/api/main.go starts the app
  -> internal/router registers /api/v1/referrals/{id}
  -> internal/middleware checks request ID, auth, and logging
  -> internal/handler/referral.go decodes and validates HTTP input
  -> internal/service/referral.go applies business rules
  -> internal/repository/referral.go reads/writes the database
  -> handler writes status and JSON response
```

Three typical Go interfaces in that flow are:

```go
// chi routes standard-library HTTP handlers.
r.Get("/referrals/{id}", referralHandler.Get)

// A handler receives the standard library request and response writer.
func (h *ReferralHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	referral, err := h.service.Get(r.Context(), id)
	if err != nil {
		http.Error(w, "referral not found", http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(w).Encode(referral)
}
```

This illustrates the shape only; production code should consistently encode JSON, set content types, and map application errors to responses.

## Where the shown FastAPI files would land in this repository

This Go backend already uses these related packages:

| Current Go path | Similar responsibility in the Python screenshot |
|---|---|
| `cmd/referral-system/main.go` | `app/main.py` application startup and dependency wiring |
| `internal/router/` | `app/api/v1/router.py` route registration |
| `internal/handler/` | `app/api/v1/endpoints/*_api.py` HTTP endpoint functions |
| `internal/service/` | `app/services/` business use cases |
| `internal/repository/` | Database access, often placed in `core/database.py` or mixed into services in smaller Python apps |
| `internal/model/` | `app/models/` domain or persistence models |
| `internal/validation/` | `app/validators/` and parts of `app/schemas/` |
| `internal/config/`, `internal/database/`, `internal/middleware/` | `app/core/` configuration, database setup, and request middleware |
| `internal/lib/` | Focused integrations/utilities such as `app/messaging/` and selected `app/util/` modules |
| `static/`, `templates/` | Static assets and `app/templates/` |

The current backend is organized around technical layers (handlers, services, repositories). As it grows, a feature-oriented layout is also idiomatic, for example `internal/referral/` containing its handler, service, repository, and types. Choose one organization style and keep related code easy to find; Go does not require every app to use the same tree.

## A practical rule for deciding where a Go file belongs

If it starts a program, put it under `cmd/<program>/main.go`. If it handles HTTP details, put it in a handler package. If it implements business decisions, put it in a service or feature package. If it talks to a database or provider, put it in a repository or integration package. If it is only configuration, middleware, validation, or a domain type, use a focused package under `internal/`.

Do not translate Python files one-for-one mechanically. Translate each file's responsibility, then group Go files into packages that share a purpose and can be imported together.
