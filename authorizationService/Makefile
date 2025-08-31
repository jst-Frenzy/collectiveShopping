DB_DSN := "postgres://postgres:12345@auth-db:5432/authorization?sslmode=disable"
MIGRATE := /go/bin/migrate -path ./migrations -database $(DB_DSN)

migrate-new:
	migrate create -ext sql -dir ./migrations ${NAME}

migrate:
	$(MIGRATE) up

migrate-down:
	$(MIGRATE) down