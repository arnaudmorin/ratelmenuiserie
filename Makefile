.PHONY: run check test photos docker deployhook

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

# Webhook receiver for the server, built in Docker (no Go needed there).
deployhook:
	docker run --rm -v "$(CURDIR)":/src -w /src -e CGO_ENABLED=0 golang:1.26-alpine \
		go build -buildvcs=false -trimpath -ldflags="-s -w" -o deployhook ./cmd/deployhook
