run: upload_env run_docker
	go run cmd/*.go

test: upload_env run_docker
	go test ./test/*.go -v

upload_env: .env
	set -a && source .env && set +a

run_docker:
	docker compose up -d
