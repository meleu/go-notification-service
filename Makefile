.DEFAULT_GOAL := build

.PHONY:fmt vet build

fmt:
	go fmt ./...

vet: fmt
	go vet ./...

test: vet
	go test ./...

# there's nothing to build
# build: vet
# 	go build

clean:
	go clean

