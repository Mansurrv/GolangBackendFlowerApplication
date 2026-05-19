# Migrations

This project uses **MongoDB**. Instead of SQL migrations, we run **programmatic, versioned Mongo migrations** at startup (Render-friendly).

What currently runs:
- `internal/adapters/outbound/mongo/migrations` ensures non-breaking indexes and records applied versions in the `schema_migrations` collection.

Notes:
- Migrations are intentionally limited to **safe** operations (e.g., indexes) to avoid changing business behavior.

