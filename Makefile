.PHONY: build install clean test run dev deploy

BINARY_NAME=ads-recycletokend
VERSION?=dev
LDFLAGS=-ldflags "-X main.Version=${VERSION}"

build:
	go build ${LDFLAGS} -o bin/${BINARY_NAME} cmd/ads-recycletokend/main.go

build-all:
	GOOS=linux GOARCH=amd64 go build ${LDFLAGS} -o bin/${BINARY_NAME}-linux-amd64 cmd/ads-recycletokend/main.go
	GOOS=darwin GOARCH=amd64 go build ${LDFLAGS} -o bin/${BINARY_NAME}-darwin-amd64 cmd/ads-recycletokend/main.go
	GOOS=darwin GOARCH=arm64 go build ${LDFLAGS} -o bin/${BINARY_NAME}-darwin-arm64 cmd/ads-recycletokend/main.go
	GOOS=windows GOARCH=amd64 go build ${LDFLAGS} -o bin/${BINARY_NAME}-windows-amd64.exe cmd/ads-recycletokend/main.go

install: build
	cp bin/${BINARY_NAME} /usr/local/bin/

clean:
	rm -rf bin/
	go clean

test:
	go test -v ./...

run: build
	./bin/${BINARY_NAME} daemon start --foreground

dev: build
	./bin/${BINARY_NAME} setup

deploy:
	ansible-playbook -i deploy/ansible/inventory.yml deploy/ansible/playbook.yml

deploy-local: build
	ansible-playbook -i deploy/ansible/inventory.yml deploy/ansible/playbook.yml --extra-vars "oracletokend_version=local"

fmt:
	go fmt ./...

lint:
	golangci-lint run

tidy:
	go mod tidy
