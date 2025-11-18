.DEFAULT_GOAL := build

.PHONY:fmt vet build

test:
	go test -v ./...

fmt:
	go fmt ./...

vet: fmt
	go vet ./...

# there's nothing to build
# build: vet
# 	go build

clean:
	go clean

