# Reasoning & Design Decisions

## 1. Clean Architecture
I adopted **Clean Architecture** to ensure separation of concerns and testability.
- **Handlers** are valid "ports" that drive the application. They don't know about SQL.
- **Services** contain core business logic (like standardizing Age calculation). They can be unit tested without a real database.
- **Repositories** are simple gateways to the database, ensuring the Service doesn't leak SQL details.

## 2. Dynamic Age Calculation
**Decision**: Age is **NOT** stored in the database.
**Why?**
- **Data Integrity**: Storing Age violates 3rd Normal Form as it is a derived attribute dependent on `dob`.
- **Maintenance**: Storing Age requires a daily cron job to update every user record. Calculating it on-the-fly (`time.Now() - dob`) is O(1) and always accurate.

## 3. SQLC vs ORM
**Decision**: Used **SQLC** (simulated) over GORM.
**Why?**
- **Performance**: SQLC generates raw, optimized Go code using `pgx`, avoiding reflection overhead.
- **Type Safety**: Queries are checked against the schema at compile time (in a real env), preventing runtime SQL errors.
- **Control**: Full control over SQL execution plans.

## 4. Observability
- **Uber Zap**: Chosen for its zero-allocation logging, crucial for high-throughput APIs.
- **Request IDs**: Injected into every request context and return header. This allows tracing a single user action across logs, even in distributed systems.

## 5. End-to-End Request Flow
1. **Middleware**: Injects `RequestID`, starts timer.
2. **Handler**: `POST /users` -> Validates struct using tags (`required`, `datetime`).
3. **Service**: formatting/parsing `dob`, calls Repo.
4. **Repository**: Executes `INSERT INTO ... RETURNING ...`.
5. **Service**: Receives DB model, calculates `Age` using `time.Now()`, returns DTO.
6. **Handler**: Returns JSON 201 Created.
7. **Middleware**: Logs `status=201`, `duration=150µs`.
