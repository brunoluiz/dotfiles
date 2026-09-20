---
name: backend-api-benchmark
description: Build, adapt, review, or compare a reusable multi-protocol backend API benchmark across languages and frameworks. Use when implementing a benchmark to-do API with PostgreSQL, Redis, Basic Auth ownership, REST, RPC, MCP, OpenTelemetry, migrations, and integration tests, or when adapting its specification to a new technology stack.
user-invocable: true
compatibility: Designed for coding agents building backend applications in any language or framework.
---

# Backend API Benchmark

## Reference

Read [`references/BENCHMARK_SPEC.md`](references/BENCHMARK_SPEC.md) before planning, implementing, reviewing, or comparing a benchmark project. It is the complete behavioral contract and acceptance criteria.

Also load the canonical contract references before scaffolding or implementing:

- [`references/openapi.yaml`](references/openapi.yaml)
- [`references/service.proto`](references/service.proto)
- [`references/mcp-tools.json`](references/mcp-tools.json)
- [`references/0001_init.sql`](references/0001_init.sql)

A workspace `BENCHMARK_SPEC.md` may extend the bundled reference. When present, diff it against the bundled reference and record every difference in `DECISIONS.md` with a rationale before implementing. The workspace spec then becomes canonical for that repository; any undocumented behavioral difference is a deviation.

## Workflow

1. Inspect the repository and both applicable specifications.
2. Complete the benchmark profile with the chosen language, framework, runtime, dependency manager, database layer, migration tool, Redis client, protocol implementations, OpenTelemetry implementation, and test framework.
3. Copy the canonical `openapi.yaml`, `service.proto`, `mcp-tools.json`, and `0001_init.sql` files into the implementation repository at their documented locations before generating code or writing migrations.
4. Use current official documentation before selecting ecosystem-specific libraries or APIs. Prefer idiomatic tools and document non-obvious decisions.
5. Implement the bundled specification without duplicating domain behavior across HTTP, RPC, and MCP transports.
6. Run every documented validation command and check the implementation against the bundled acceptance checklist.

During implementation, run the standalone API conformance tool after the application, PostgreSQL, Redis, HTTP server, and gRPC server are available. It exercises HTTP health, authentication, profile updates, validation, CRUD, pagination, filtering, ownership isolation, overview counts, cascade deletion, observable cache invalidation, and gRPC authentication plus `GetMe`/`CreateList` calls:

```sh
DEMO_USER_A='test-user-a:test-password-a' \
DEMO_USER_B='test-user-b:test-password-b' \
./.agents/skills/backend-api-benchmark/apitest
```

Use `--http` and `--grpc` for non-default ports, `--wait` to change startup polling, `--json` for CI output, and `--v` to print requests. The credentials must refer to two development/test users provisioned by the implementation; do not commit them.

## Scope Discipline

Keep the bundled specification stable for comparable implementations. Treat rate limiting, idempotency keys, deployment manifests, load testing, and optimistic concurrency controls as optional extensions unless the project specification explicitly requires them.
