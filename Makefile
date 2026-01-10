include .env

.PHONY: migrate-up migrate-down migrate-status migrate-create migrate-reset sqlc-generate db-setup

# Run all pending migrations
migrate-up:
	goose -dir sql/schemas postgres $(DB_URL) up

# Rollback the last migration
migrate-down:
	goose -dir sql/schemas postgres $(DB_URL) down

# Show migration status
migrate-status:
	goose -dir sql/schemas postgres $(DB_URL) status

# Create a new migration file (usage: make migrate-create name=add_posts_table)
migrate-create:
	goose -dir sql/schemas create $(name) sql

# Rollback all migrations
migrate-reset:
	goose -dir sql/schemas postgres "$(DB_URL)" reset

# Generate sqlc code
sqlc-generate:
	sqlc generate

# Setup database: run migrations and generate code
db-setup: migrate-up sqlc-generate
