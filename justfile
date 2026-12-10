set dotenv-load

run:
    docker compose up web --build

lint:
    golangci-lint run --fix

test:
    go test ./...

sqlc-generate:
    go tool sqlc generate

migrate := "migrate -database \"$DATABASE_DSN\" -path migrations"

create_migration name:
    migrate create -ext sql -dir migrations -seq {{name}}

migration_status:
    {{migrate}} version

migrate_up:
    {{migrate}} up

force_migrate_up version:
    {{migrate}} force {{version}}

migrate_down version:
    {{migrate}} down {{version}}
