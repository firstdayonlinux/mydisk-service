include .env
export

CONN = postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(CONN)" up

migrate-down:
	migrate -path migrations -database "$(CONN)" down