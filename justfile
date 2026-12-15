set dotenv-load

doc port="8080":
    pkgsite -http=:{{port}}

run:
    docker compose up web --build

lint:
    golangci-lint run

test:
    go test -bench=. -benchmem ./... -coverprofile=coverage.out && go tool cover -func=coverage.out | tail -n 1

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
