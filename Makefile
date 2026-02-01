.PHONY: run-a run-b build-a build-b tidy

run-a:
	go run ./service-a

run-b:
	go run ./service-b

build-a:
	go build -o bin/service-a ./service-a

build-b:
	go build -o bin/service-b ./service-b

tidy:
	go mod tidy
