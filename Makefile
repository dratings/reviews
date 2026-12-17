.PHONY: run_api migrate_up migrate_down generate

run_api:
	go run ./cmd/api

migrate_up:
	go run ./cmd/migrator -cmd=up

migrate_down:
	go run ./cmd/migrator -cmd=down

generate:
	bash scripts/generate.sh
