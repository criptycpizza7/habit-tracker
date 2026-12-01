.PHONY: http migration upgrade downgrade tg test_common test_http

-include .env
export

DB_HOST ?= localhost
DB_PORT ?= 5432
POSTGRES_USER ?= db_user
POSTGRES_PASSWORD ?= db_password
POSTGRES_DB ?= habit_tracker
DB_SSLMODE ?= disable

DB_DSN ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(POSTGRES_DB)?sslmode=$(DB_SSLMODE)

http:
	go run http/cmd/main/main.go

tg:
	go run tg/cmd/main/main.go

migration:
	migrate -path db/migrations -database "$(DB_DSN)" create -ext sql -dir db/migrations $(name)

upgrade:
	migrate -path db/migrations -database "$(DB_DSN)" up

downgrade:
	migrate -path db/migrations -database "$(DB_DSN)" down

test_common:
	go test ./common/...

test_http:
	go test ./http/...
