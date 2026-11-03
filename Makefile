.PHONY: run build test tidy fmt vet check clean

BINARY :=bin/goserver.exe

run: 
	go run .

build:
	go build -o $(BINARY) .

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