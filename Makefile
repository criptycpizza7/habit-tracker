.PHONY: http migration upgrade downgrade tg test_common test_http

http:
	go run http/cmd/main/main.go

tg:
	go run tg/cmd/main/main.go

migration:
	migrate -path db/migrations -database "postgres://db_user:db_password@localhost:5432/habit_tracker?sslmode=disable" create -ext sql -dir db/migrations $(name)

upgrade:
	migrate -path db/migrations -database "postgres://db_user:db_password@localhost:5432/habit_tracker?sslmode=disable" up

downgrade:
	migrate -path db/migrations -database "postgres://db_user:db_password@localhost:5432/habit_tracker?sslmode=disable" down

test_common:
	go test ./common/...

test_http:
	go test ./http/...
