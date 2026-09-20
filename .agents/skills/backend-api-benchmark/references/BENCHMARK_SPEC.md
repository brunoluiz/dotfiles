# Backend API Benchmark Specification

## Purpose

This specification defines a small, repeatable backend project for evaluating how a language and framework ecosystem structures, operates, and tests an application. It is intentionally technology-neutral: each implementation uses the same behavior and acceptance criteria while documenting ecosystem-specific decisions.

## Benchmark Profile

Complete this section for each implementation.

| Field | Value |
| --- | --- |
| Language | `<language and version>` |
| Framework/runtime | `<framework and version>` |
| Database driver/ORM | `<library and version>` |
| HTTP implementation | `<library>` |
| RPC implementation | `<library>` |
| MCP implementation | `<library>` |
| Migration tool | `<tool>` |
| Dependency manager | `<tool>` |
| Test framework | `<tool>` |
| Redis client | `<library and version>` |
| OpenTelemetry implementation | `<library and version>` |

## Canonical Reference Material

The skill bundles the single source of truth for cross-implementation behavior:

- `references/openapi.yaml`: canonical HTTP contract, error shape, pagination parameters, and health payloads.
- `references/service.proto`: canonical RPC service, procedures, and messages.
- `references/mcp-tools.json`: canonical MCP tools, names, and JSON input schemas.
- `references/0001_init.sql`: canonical baseline database schema, constraints, and indexes.

When scaffolding a new implementation repository, copy these files into the repository, for example:

- `openapi/openapi.yaml`
- `proto/todo/v1/service.proto`
- `mcp/tools.json`
- `migrations/0001_init.sql`

Adapt only the migration wrapper or procedural syntax required by the selected migration tool. Copy the four canonical files verbatim. Any change to API operations, field names, validation limits, status codes, tables, constraints, or indexes is a deviation; record each deviation and its rationale in `DECISIONS.md` before implementing. An undocumented deviation fails the acceptance checklist.

## Scope

Build a multi-user to-do API backed by PostgreSQL, with Redis used as a cache. It manages two business entities:

- Lists organize tasks.
- Tasks belong to exactly one list.

Authenticated users own lists. The user domain provides an authenticated user profile; the to-do domain provides lists and tasks. User registration, password resets, and account management are out of scope.

The same application capabilities must be exposed through independent HTTP REST, RPC, and MCP servers. Each server listens on a distinct, configurable port.

Out of scope:

- User registration, password reset, and account management.
- Role-based access control beyond resource ownership.
- Background jobs and a web UI.

## Domain Model

### Field Definitions

`non-blank` means a value of at least one non-whitespace character after trimming leading and trailing whitespace. It is equivalent to the SQL check `char_length(btrim(value)) > 0` in the canonical schema and must be enforced by validation in every protocol, not only by the database.

### Authenticated User

| Field | Type | Rules |
| --- | --- | --- |
| `id` | UUID | Server-generated primary key. |
| `username` | string | Required and unique. |
| `display_name` | string | Required, non-blank, maximum 255 characters. Mutable by the authenticated user. |
| `password_hash` | string | Required. Never returned by an API or logged. |
| `created_at` | timestamp with time zone | Server-generated. |
| `updated_at` | timestamp with time zone | Server-maintained. |

### List

| Field | Type | Rules |
| --- | --- | --- |
| `id` | UUID | Server-generated primary key. |
| `owner_id` | UUID | Required foreign key to the authenticated user. Immutable after creation. |
| `name` | string | Required, non-blank, maximum 255 characters. |
| `created_at` | timestamp with time zone | Server-generated. |
| `updated_at` | timestamp with time zone | Server-maintained. |

### Task

| Field | Type | Rules |
| --- | --- | --- |
| `id` | UUID | Server-generated primary key. |
| `list_id` | UUID | Required foreign key to `lists.id`. |
| `title` | string | Required, non-blank, maximum 255 characters. |
| `completed` | boolean | Required; defaults to `false`. |
| `created_at` | timestamp with time zone | Server-generated. |
| `updated_at` | timestamp with time zone | Server-maintained. |

### Invariants

- A task cannot exist without its parent list.
- Deleting a list deletes its tasks.
- A task cannot be created for a nonexistent list.
- A user may access only lists they own and tasks within lists they own.
- A request for another user's resource returns the protocol's not-found result, preventing resource enumeration.
- All mutations validate inputs before writing to the database.

## Required Operations

Implement the following behavior through every supported protocol.

| Operation | Input | Result |
| --- | --- | --- |
| Get current user | none | Authenticated user's public profile. |
| Update current user | `display_name` | Updated authenticated user's public profile. |
| Get overview | none | Authenticated user's profile plus to-do aggregates and recent lists. |
| Create list | `name` | Created list. |
| Get list | list ID | List, or not-found error. |
| List lists | pagination, optional name filter, ordering | A page of the authenticated user's lists. |
| Update list | list ID, `name` | Updated list, or not-found error. |
| Delete list | list ID | Successful deletion, or not-found error. |
| Create task | list ID, `title` | Created task. |
| Get task | task ID | Task, or not-found error. |
| List tasks | list ID, pagination, optional completion and title filters, ordering | A page of tasks in that list; inaccessible or nonexistent lists return the protocol's not-found result. |
| Update task | task ID, `title` and/or `completed` | Updated task, or not-found error. |
| Delete task | task ID | Successful deletion, or not-found error. |

## Protocol Requirements

### Authentication and Authorization

All business operations require HTTP Basic Authentication. The selected RPC and MCP implementations must carry the same credentials through their idiomatic request metadata or transport mechanism.

Requirements:

- Authenticate credentials against users stored in PostgreSQL; never store plaintext passwords.
- Use a modern, adaptive password-hashing algorithm supported by the ecosystem, with parameters documented in the README.
- Return the protocol's unauthenticated result for missing or invalid credentials.
- Apply ownership checks within the application behavior or persistence query, never only at the transport layer.
- Provide a documented development and test-only user provisioning workflow that creates at least two users. Do not commit real credentials.
- Require TLS outside local development. Document how the deployment terminates or configures TLS.

### Pagination, Filtering, and Ordering

List operations must support the following request inputs across every protocol:

| Input | Rules |
| --- | --- |
| `page_size` | Optional; defaults to 20, minimum 1, maximum 100. Values outside 1-100 return a validation error. |
| `page_token` | Optional opaque cursor returned by the prior page. Invalid cursors return a validation error. |
| `sort` | `created_at` or `updated_at`; defaults to `created_at`. |
| `order` | `asc` or `desc`; defaults to `desc`. |
| List name filter | Optional case-insensitive substring match. |
| Task completion filter | Optional boolean exact match. |
| Task title filter | Optional case-insensitive substring match. |

Requirements:

- Return `items` and `next_page_token`; do not require an exact total count.
- Use a stable ordering with a unique tie-breaker, identical across all protocols, so a cursor cannot duplicate or omit records within a stable data set.
- Apply authorization before pagination and filtering.
- Return a validation error for `page_size` outside 1-100 and for invalid `page_token` cursors.
- Document the protocol-specific names and encoding of these inputs.

### HTTP REST

Expose a JSON REST API using exactly these routes:

| Method | Route | Operation |
| --- | --- | --- |
| `GET` | `/me` | Get current user |
| `PATCH` | `/me` | Update current user |
| `GET` | `/me/overview` | Get overview |
| `POST` | `/lists` | Create list |
| `GET` | `/lists` | List lists |
| `GET` | `/lists/{listId}` | Get list |
| `PATCH` | `/lists/{listId}` | Update list |
| `DELETE` | `/lists/{listId}` | Delete list |
| `POST` | `/lists/{listId}/tasks` | Create task |
| `GET` | `/lists/{listId}/tasks` | List tasks |
| `GET` | `/tasks/{taskId}` | Get task |
| `PATCH` | `/tasks/{taskId}` | Update task |
| `DELETE` | `/tasks/{taskId}` | Delete task |

Requirements:

- Return `201 Created` for successful creation and include the created resource.
- Return `204 No Content` for successful deletion.
- Return `400 Bad Request` for malformed JSON or invalid identifiers.
- Return `422 Unprocessable Content` for valid requests that fail domain validation.
- Return `404 Not Found` for missing resources.
- Return errors as JSON with exactly the canonical `Error` shape: `{ "code": string, "message": string }`, where `code` is a stable machine-readable identifier and `message` is safe, client-facing text.
- Provide `GET /healthz`, which returns `200 OK` when the process is running and able to serve requests without checking dependencies.
- Provide `GET /readyz`, which returns `200 OK` only when the process can reach PostgreSQL and Redis.

### RPC

Expose the required operations as unary RPC procedures using the selected ecosystem's idiomatic RPC implementation. ConnectRPC is the preferred protocol: use it whenever the ecosystem supports it, and otherwise choose gRPC or an ecosystem-native equivalent. Record the choice and rationale in `DECISIONS.md`; when Connect is not used, state that it was unavailable and why.

Requirements:

- Define the service contract in a versioned, checked-in IDL or equivalent contract format.
- Expose get-current-user, update-current-user, and get-overview procedures in addition to the required list and task procedures.
- Map validation errors to the protocol's invalid-argument error.
- Map missing resources to the protocol's not-found error.
- Map missing or invalid credentials to the protocol's unauthenticated error.
- Include a health-check procedure in the RPC contract and document how the HTTP health endpoints are used operationally.

### MCP

Expose the required operations as MCP tools. Tool names must be exactly:

`get_me`, `update_me`, `get_overview`, `create_list`, `get_list`, `list_lists`, `update_list`, `delete_list`, `create_task`, `get_task`, `list_tasks`, `update_task`, and `delete_task`.

Requirements:

- Publish JSON schemas for tool inputs.
- Return structured tool results on success.
- Return actionable tool errors for validation and not-found failures without leaking internal database details.
- Support a documented transport suitable for local development and automated testing.
- Document the authentication mechanism for the selected transport.

## Persistence, Caching, and Migrations

- PostgreSQL 18 or later is the source of truth. Redis is used only as a cache.
- The first migration must start from the canonical `0001_init.sql` baseline, copied into the repository's migration directory. It uses native `uuidv7()` defaults with no extensions.
- Database schema changes must be represented by ordered, version-controlled migrations.
- The migration tool must be runnable through a documented project command.
- Applying migrations to an empty database must produce a usable schema.
- Migrations must be safe to run repeatedly, either through the migration tool's tracking mechanism or explicit idempotence.
- Use database constraints for primary keys, foreign keys, required fields, and task deletion when a list is deleted.
- Add and document indexes appropriate for owner-scoped lookups and the required pagination order.
- The application must not silently apply destructive schema changes at startup in production-oriented configuration.

### Transaction and Cache Consistency

Deleting a list is the required multi-step mutation:

1. Verify the authenticated user owns the list.
2. Delete the list and its tasks from PostgreSQL.
3. Invalidate Redis entries related to the list and its tasks.

Requirements:

- Perform the ownership check and database mutation in one PostgreSQL transaction where appropriate.
- Use database foreign-key cascading for task deletion.
- Commit the database transaction before invalidating Redis cache entries.
- If cache invalidation fails, the database deletion remains successful. Emit a structured log and telemetry signal for the cache failure.
- Document the selected transaction API, error-handling approach, and database/cache consistency trade-off.
- Add an integration test covering successful deletion and Redis invalidation failure.

### Caching

- Cache individual list and task reads and list-operation results using Redis.
- Use a cache-aside strategy with a finite, configurable TTL as the default. A read-through strategy is acceptable only with a recorded rationale in `DECISIONS.md`.
- Invalidate affected entries after every successful create, update, or delete. A stale cache must not make deleted or unauthorized data visible.
- Scope every cache key that holds user-specific data by the authenticated user ID. All list, task, and overview cache entries are user-specific.
- Cache failures must not prevent correct reads or writes from PostgreSQL; emit a structured log entry and an OpenTelemetry cache-error signal, then continue without the cache.
- Do not cache credentials, authorization decisions, or password hashes.

## Configuration and Tooling

- Use `mise` to install or manage required developer binaries, such as the language runtime, database tooling, code generators, and linters.
- Use the language ecosystem’s standard dependency manager and lockfile where applicable.
- Support configuration defaults and environment-variable overrides. Validate the resolved configuration at startup and document its precedence order.
- Configure the database through `DATABASE_URL`; do not commit credentials.
- Configure Redis through `REDIS_URL`; do not commit credentials.
- Configure listener ports through environment variables. Recommended defaults are HTTP `8080`, RPC `8081`, and MCP `8082` when the selected MCP transport uses a network listener.
- Provide a local PostgreSQL and Redis development setup, such as Docker Compose or an equivalent documented workflow.
- Provide a Dockerfile for the application and a Docker Compose configuration that starts the application, PostgreSQL, and Redis together. The documented local setup must work through Docker without requiring host-installed runtime dependencies beyond Docker and `mise`.
- Build a production-ready application image that runs as a non-root user and contains only required runtime dependencies. Use a multi-stage build when it is idiomatic for the selected toolchain, and document image build and run commands.
- All common operations must be executable from a clean checkout using documented commands: install tools, install dependencies, start PostgreSQL, migrate, run the application, test, format, and lint.
- Provide one non-interactive developer command that performs setup, test, lint, format verification, and full CI verification. It may compose smaller commands, but must be the documented default for validating a clean checkout.

## Architecture Expectations

- Organize the implementation into language-idiomatic modules, packages, namespaces, libraries, or equivalent units with clear responsibilities and no avoidable dependency cycles. Do not require a particular architectural pattern, directory tree, or number of layers.
- Keep user-profile behavior separate from to-do behavior. The to-do unit may own both lists and tasks; do not split it merely because those concepts persist in separate tables.
- Implement the overview as a cross-domain application workflow. Keep protocol handling separate from reusable business behavior so HTTP, RPC, and MCP do not duplicate domain workflows.
- Isolate database, cache, telemetry, configuration, and other infrastructure-specific concerns when that improves clarity or testability. Do not introduce formal ports, adapters, or abstractions without a current use case.
- Keep transport handlers thin: they decode protocol inputs, invoke application behavior, and encode protocol outputs.
- Keep domain behavior independent from HTTP, RPC, MCP, and database-specific types where practical in the selected ecosystem.
- Keep the user-profile and to-do domains separate. The to-do domain may reference only a user identity value, never the user entity; user-profile code must not import list or task models.
- Implement the overview aggregate as application-layer composition over both domains, not inside either domain. It is the required cross-domain read and must expose how the stack avoids a dependency cycle.
- Centralize validation and error mapping so behavior is consistent across protocols.
- Provide one explicit composition root that wires configuration, PostgreSQL, Redis, telemetry, and HTTP, RPC, and MCP transports. Use dependency injection or the ecosystem’s idiomatic equivalent, and document why that approach fits the stack.
- Avoid abstractions with no current use case. Explain notable boundaries and deviations from these expectations.
- Follow the selected language, framework, and toolchain's idiomatic patterns. Make production-oriented choices for configuration, dependency lifecycle, errors, security, observability, testing, and deployment; do not implement the project as a hobby-only example.

### Suggested Responsibilities

Use the selected ecosystem's conventional project layout. The implementation may map these responsibilities to directories, packages, namespaces, libraries, or other language-native units, and may combine them when the result remains cohesive:

| Responsibility | Examples |
| --- | --- |
| Entry and composition | Startup, configuration, dependency wiring, lifecycle management. |
| User profile | Authenticated profile behavior and identity boundary. |
| To-do | Related list and task behavior. |
| Overview | Cross-domain aggregate composition. |
| Transports | HTTP, RPC, and MCP decoding and encoding. |
| Infrastructure | PostgreSQL, Redis, telemetry, and external integrations. |

Document the selected module layout and dependency direction. Do not create empty layers, generic utility modules, or one module per table solely to match this guide.

## Cross-Domain Overview Aggregate

`GetMyOverview` is the required aggregate that combines both domains. It returns the authenticated user's public profile plus:

- `list_count`, `task_count`, and `completed_task_count` for that user.
- `recent_lists`: up to 5 of the user's most recently updated lists, each with its identifier, name, timestamps, and task counts.

Requirements:

- Implement the aggregate in the application layer by composing user-profile and to-do repositories or query ports. Do not place to-do query logic inside the user domain or user-profile logic inside the to-do domain.
- Enforce the fixed dependency direction: user-profile code must not import list or task models; to-do code may depend only on an opaque authenticated user identity.
- Avoid handler-level joins and N+1 queries. Use repository methods, joins, or other efficient queries idiomatic to the selected data-access library.
- Return committed state after profile, list, or task mutations. If the aggregate is cached, the existing Redis invalidation, user-scoping, and fallback rules apply.
- Document the module layout, dependency direction, and how the selected language or toolchain prevents or detects a cycle.

## Observability and Failure Handling

- Instrument HTTP, RPC, and MCP request handling with OpenTelemetry traces. Propagate incoming trace context when supported by the transport.
- Instrument PostgreSQL and Redis client calls with OpenTelemetry traces when supported by the selected libraries.
- Emit OpenTelemetry metrics for request count, request duration, error count, and cache hits and misses, labeled with low-cardinality dimensions only.
- Export telemetry using OpenTelemetry Protocol (OTLP), with endpoint and sampling configuration supplied through environment variables.
- Emit structured logs for server startup, request failures, database or cache failures, and migration failures. Include trace and span IDs when a span is active.
- Do not log credentials, authorization headers, connection strings, complete request bodies, page tokens, or sensitive user data.
- Return safe, client-facing errors. Preserve detailed causes in server logs where appropriate.
- Shut down gracefully: stop accepting new work and close database resources when the process receives a termination signal.

## Reliability and API Safety

- Validate configuration at startup and fail fast with actionable messages for missing or invalid required configuration.
- Apply request-body limits and server timeouts and document the exact values in the `README.md`.
- Propagate request cancellation and deadlines to PostgreSQL and Redis operations when supported by the ecosystem.
- Version externally consumed API contracts and document the compatibility policy.
- Publish an OpenAPI contract for the HTTP API for frontend consumption. Start from the canonical `openapi.yaml`, copied into the repository. Choose and document exactly one contract workflow:
  1. Spec-first: the version-controlled OpenAPI document is the source of truth and generates server code, request/response types, or clients as supported by the stack.
  2. Code-first: application code is the source of truth and generates the OpenAPI document, which must remain compatible with the canonical contract.
- Spec-first is the default workflow; choose code-first only when the selected stack does not support spec-first, and record the rationale in `DECISIONS.md`.
- Implement RPC procedures from the canonical `service.proto` and MCP tools from the canonical `mcp-tools.json`, including operation names, field names, and validation limits.
- Verify the generated contract or generated code is current in CI. Do not maintain duplicate handwritten API definitions.
- When RPC, ORM, or schema code is generated, document the generated-versus-authored boundary and verify generation is current in CI.
- Add a non-interactive CI command or workflow that runs formatting checks, linting, unit tests, integration tests, and contract/code generation verification.
- Format all authored source, configuration, and documentation files with the ecosystem's canonical formatter; where the ecosystem provides one, using it is required. Include formatter checks in CI and do not hand-author minified, compressed, or needlessly dense files.

## Testing Requirements

### Automated Tests

- Unit test domain validation and any nontrivial business behavior.
- Test each repository or data-access implementation against PostgreSQL, not only mocks.
- Test cache hits, invalidation after mutations, and graceful fallback when Redis is unavailable.
- Test authentication failures and that one user cannot read or mutate another user's lists or tasks through every protocol.
- Test the overview aggregate through every protocol, including user isolation and updated counts after list, task, and profile mutations.
- Test pagination stability and filters with more records than one page.
- Include at least one end-to-end integration test that:
  1. Starts with isolated PostgreSQL and Redis instances.
  2. Applies migrations and provisions two test users.
  3. Starts the application.
  4. Creates a list and task through one authenticated protocol.
  5. Reads or updates that task through a different authenticated protocol.
  6. Verifies persisted state, cache invalidation, and ownership isolation.
  7. Verifies readiness behavior when a required dependency is unavailable.
  8. Cleans up all resources.
- The integration test must run without depending on developer-provided infrastructure, credentials, or a manual migration step.
- Tests must be deterministic and safe to run repeatedly and in parallel where the test framework supports it.

### Minimum Behavioral Coverage

- Valid list and task creation.
- Reading and updating the authenticated user's public profile.
- Overview aggregate counts, recent lists, ownership isolation, and committed state after mutations.
- Invalid blank names and titles.
- Missing list and task behavior.
- Task creation for a missing list.
- List deletion cascading to tasks.
- Authentication failures and ownership isolation.
- Cursor pagination, filtering, and stable ordering.
- Liveness and readiness behavior when PostgreSQL and Redis are available and unavailable.

## Documentation Deliverables

Include a `README.md` that contains:

- A short architecture overview and directory layout.
- The separation between the user-profile and to-do domains.
- Prerequisites and exact commands for local setup.
- Environment variables and default ports.
- Commands for local dependency services, user provisioning, migrations, running all servers, tests, formatting, linting, and CI verification.
- Docker build and Docker Compose commands for the complete local application setup.
- HTTP, RPC, and MCP usage examples.
- A concise decision record for the framework, database layer, Redis client and cache strategy, migration tool, RPC library, MCP library, telemetry implementation, and test strategy.
- Authentication setup, password-hashing choice, development credentials workflow, and authorization model.
- Telemetry export configuration, metrics, log fields, and liveness/readiness semantics.
- Explanations of language- or ecosystem-specific practices that may be unfamiliar to a developer new to that stack.
- Known trade-offs and deliberately omitted production concerns.

Include a `DECISIONS.md` that documents the implementation in a quick-to-scan format:

- The language, framework, and toolchain choices, including notable alternatives considered.
- Dependency management, configuration layering, and composition-root approach.
- PostgreSQL driver or ORM, migration tool, transaction API, indexes, and Redis consistency strategy.
- Overview aggregate composition, module dependency direction, and how cycles between user-profile and to-do code are prevented.
- HTTP, RPC, MCP, and OpenAPI contract workflow, including generated-versus-authored boundaries.
- Authentication, ownership authorization, password hashing, deployment image, telemetry, logging, and test strategy.
- Language- or framework-specific idioms used in the implementation and the production trade-offs they represent.

## Acceptance Checklist

- [ ] A clean checkout can install required tools with `mise` and install project dependencies.
- [ ] A developer can start PostgreSQL and Redis, provision users, apply migrations, and run the application using documented commands.
- [ ] A Dockerfile and Docker Compose configuration start the application, PostgreSQL, and Redis using documented commands.
- [ ] The production image runs as a non-root user and contains only required runtime dependencies.
- [ ] Configuration defaults, environment overrides, validation, and precedence are documented and tested.
- [ ] PostgreSQL persists users, lists, and tasks according to the domain model and invariants.
- [ ] The repository contains the copied canonical OpenAPI, RPC, MCP, and baseline migration files, with any deviations documented.
- [ ] List deletion has documented transaction and cache consistency behavior, including tested cache-invalidation failure handling.
- [ ] HTTP REST, RPC, and MCP expose every required operation on distinct configurable ports or documented transports.
- [ ] Basic authentication and ownership authorization are enforced consistently across protocols.
- [ ] The authenticated user can retrieve and update their public profile through every supported protocol, including HTTP `GET` and `PATCH /me`.
- [ ] The overview aggregate works through every supported protocol, reflects committed state, isolates users, and preserves the documented user-profile and to-do dependency direction.
- [ ] The implementation uses language-idiomatic modular boundaries: user-profile and to-do behavior are separate, the to-do unit groups related list and task behavior, and transports do not duplicate business workflows.
- [ ] Pagination, filtering, and stable ordering work consistently across protocols.
- [ ] Redis caching, invalidation, and fallback behavior meet the caching requirements.
- [ ] Liveness and readiness endpoints correctly report process and dependency health.
- [ ] OpenTelemetry traces and metrics, plus safe structured logs, are emitted as specified.
- [ ] The OpenAPI source-of-truth workflow is documented and contract/code generation freshness is verified in CI.
- [ ] Automated unit, database, and end-to-end integration tests pass.
- [ ] All authored files pass the ecosystem's canonical formatter check; formatter, lint, and CI verification commands pass in CI.
- [ ] One non-interactive developer command validates a clean checkout end to end.
- [ ] The README and `DECISIONS.md` document all required setup, usage, tooling, and design decisions.

## Evaluation Notes

When comparing implementations, assess the following against the acceptance criteria rather than requiring identical internal designs. Each criterion is judged on observable behavior, not stylistic preference:

- Clean-checkout developer experience from tool install to a passing integration test.
- Idiomatic use of the language and framework that remains readable and explainable.
- Configuration, composition-root, code-generation, and developer-validation workflows that a developer can execute from the `README.md` alone.
- Transport, application, and persistence concerns separated, with no abstraction that has no current use case.
- User-profile and to-do domains separated with the documented dependency direction and no cycle.
- Overview aggregate composed in the application layer via efficient, non-N+1 queries.
- Security boundaries, schema migrations, caching, error handling, observability, and graceful shutdown implemented and documented.
- Consistent behavior across HTTP, RPC, and MCP.
- Tests that are realistic, isolated, deterministic, and maintainable.
- Documentation that a developer unfamiliar with the ecosystem can follow without guessing.
