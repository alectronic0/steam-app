.PHONY: ui build run test lint lambda docker clean

ui:
	npm run build

build: ui
	go build -o bin/server ./cmd/server

run: ui
	go run ./cmd/server

test:
	go test -race ./...
	npx jest --ci

lint:
	go vet ./...
	npm run lint
	npx tsc --noEmit

# AWS Lambda (provided.al2023, arm64), use with a Function URL
lambda: ui
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -trimpath -ldflags="-s -w" -o bootstrap ./cmd/server
	zip -q lambda.zip bootstrap

docker:
	docker build -t steam-app .

clean:
	rm -rf bin bootstrap lambda.zip coverage
	find web/dist -type f ! -name .gitkeep -delete
