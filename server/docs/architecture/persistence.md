# 💾 Persistence & Database

## 1. Workflow (sqlc + goose)
1.  **Migrations:** Define schema changes in `migrations/` using **Goose**.
2.  **Queries:** Define SQL queries in `internal/db/*.sql`.
3.  **Generation:** Run `sqlc generate`. This outputs Go code to `internal/db`.
4.  **Usage:** Domain repositories (`internal/{concept}/repository.go`) wrap the generated `internal/db` code to satisfy domain interfaces.

## 2. Database Conventions
- **Primary Keys:** MUST use `uuid.UUID` (`github.com/google/uuid`).
- **Timestamps:**
  - `created_at` (Default `NOW()`)
  - `updated_at` (On Update `NOW()`)
  - `deleted_at` (Optional, for soft deletes only)
- **Organization Isolation:** core tables MUST include `organization_id` for multi-tenancy.

## 3. Schema Documentation
Refer to [docs/DATABASE.md](../DATABASE.md) for the ER Diagram and specific table definitions.
