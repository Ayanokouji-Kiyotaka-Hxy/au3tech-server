.PHONY: run build test tidy fmt vet check clean

BINARY :=bin/goserver.exe

run: 
	go run cmd/server/main.go

build:
	go build -o $(BINARY) cmd/server/main.go

test:
	go test ./...

tidy:
	go mod tidy

fmt:
	gofmt -w .

vet:
	go vet ./...

check: fmt vet test

clean:
	go clean
	cmd /c if exist bin rmdir /s /q bin