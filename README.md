# Overview

This service is a lightweight in-memory HTTP API written in Go that parses structured communication data from local resource files at startup and exposes two endpoints for querying that data.

## Key Design Decisions

- **In-memory data store**
  - Data is loaded once at startup into a `map[string][]Record`
  - This avoids database dependency and keeps the service fast and simple as required

- **File-driven extensibility**
  - New communication types can be added by dropping new files into the `/resources` directory
  - The system dynamically loads and parses all files without requiring code changes

- **Generic record structure**
  - Records are stored as `map[string]string` to allow flexible schema evolution across data types
  - Normalization (e.g., timestamp formatting, ID injection) is handled at parse time

- **HTTP layer separation**
  - Parsing logic is isolated from HTTP handlers
  - Handlers operate only on the in-memory store

- **Validation strategy**
  - Strict validation is applied to required request fields (`FromTime`, `ToTime`, `DataTypes`)
  - Invalid or malformed requests return appropriate `400` responses

---

# Task 1 Follow Up: Database Design

If this system were moved to a persistent storage model, I would likely design a **hybrid schema approach**:

## 1. Core Table (normalized structure)

A primary table such as:

- `communications`
  - `id` (primary key)
  - `type` (Sms, Email, ChatMessage)
  - `timestamp`
  - `source_file` (optional lineage tracking)

## 2. Flexible payload storage

Since each communication type has different fields:

- Store type-specific attributes in a:
  - JSONB column (PostgreSQL), or
  - separate type-specific tables if stricter relational integrity is required

Example:
- `sms_details`
- `email_details`
- `chat_message_details`

## 3. Indexing strategy

- Index on `(type, timestamp)` for efficient filtering
- Possibly partition by `type` or time range if data grows large

## 4. Ingestion strategy

- Batch ingestion at startup becomes:
  - ETL pipeline or background job
- Future scaling could move parsing into an async ingestion service

---

# Task 2 Optional Question: Authentication Strategy

For the `TimeFilter` endpoint, I would introduce **JWT-based authentication**.

## Approach

- Clients authenticate via a login endpoint
- Server issues a signed JWT containing:
  - user identity
  - expiry timestamp
  - optional role/permissions

## Request flow

- Client includes token in header:
  ```
  Authorization: Bearer <token>
  ```

## Server-side validation

- Middleware validates:
  - signature
  - expiry
  - optionally user permissions for accessing certain data types

## Why JWT

- Stateless (no session storage required)
- Scales well for distributed systems
- Easy to integrate with middleware in Go HTTP servers

---

# Task 3: CI/CD Strategy

A CI/CD pipeline for this service would focus on **automated validation, build reliability, and safe deployment**.

## CI (Continuous Integration)

On every pull request:

- Run `go fmt` to enforce consistent formatting
- Run `go vet` for static analysis and detection of common bugs
- Run linting (e.g., `golangci-lint`) to enforce code quality standards
- Execute unit tests (`go test ./...`)
- Run race detector (`go test -race ./...`) to catch concurrency issues
- Optionally build the binary to ensure successful compilation

## CD (Continuous Deployment)

On merge to main:

- Build and tag a Docker image
- Push image to a container registry (e.g., Docker Hub or ECR)
- Deploy to target environment (VM or Kubernetes)

## Deployment strategy

- Use rolling deployments to avoid downtime
- Include health checks for safe rollout validation
- Optionally support blue/green deployments for safer releases