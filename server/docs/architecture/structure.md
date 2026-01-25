# 🏗️ Project Structure & Architecture

## 1. Architectural Philosophy
The project is organized by **DDD** (Domain-Driven Design). We prioritize **interfaces as types** to ensure decoupling.

## 2. Standard Folder Structure
We adhere to the [Standard Go Project Layout](https://github.com/golang-standards/project-layout).

```text
.
├── cmd/
│   └── api/
│       └── main.go            # Entry Point: Dependency injection & server startup
├── migrations/                # Goose migration files (.sql)
├── sqlc.yaml                  # SQLC configuration
├── internal/
│   ├── domain/                # DTOs & Shared types (Prevents circular imports)
│   ├── db/                    # SQLC: Queries & Generated code (Raw Repository)
│   ├── {concept}/             # Bounded Contexts (e.g., membership, billing)
│   │   ├── interface.go       # Repository & Service interfaces
│   │   ├── repository.go      # Adapter: Wraps internal/db
│   │   └── service.go         # Domain Logic
│   └── ports/                 # Driving Adapters (Entry Points)
│       └── http/              # Handlers, Router, Middleware
```

### Key Rules
1.  **Entry Point:** The application entry point MUST be `cmd/api/main.go`. (Note: The root `main.go` is temporary/testing).
2.  **Concept Isolation:** Each domain concept has its own folder.
3.  **Shared Logic:** Use `internal/domain` for shared types to avoid circular dependencies.
