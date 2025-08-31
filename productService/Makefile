DB_DSN := "postgres://postgres:12345@product-db:5432/products?sslmode=disable"
MIGRATE := /go/bin/migrate -path ./migrations -database $(DB_DSN)

migrate-new:
	migrate create -ext sql -dir ./migrations ${NAME}

migrate:
	$(MIGRATE) up

migrate-down:
	$(MIGRATE) down