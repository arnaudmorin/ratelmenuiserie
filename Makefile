.PHONY: run check test photos docker

# Local preview on http://localhost:8080
run: photos
	go run . serve -noindex

photos:
	go run . build

check:
	go run . check

test:
	go vet ./... && go test ./...

docker:
	docker compose up -d --build
