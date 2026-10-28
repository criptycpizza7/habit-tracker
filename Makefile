.PHONY: http migration

http:
	go run http/cmd/main/main.go

migration:
	migrate -path db/migrations -database "postgres://db_user:db_password@localhost:5432/habit_tracker?sslmode=disable" up

downgrade:
	migrate -path db/migrations -database "postgres://db_user:db_password@localhost:5432/habit_tracker?sslmode=disable" down
