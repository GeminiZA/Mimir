.PHONY: build
build: proto
	go build -o Mimir cmd/server/main.go

.PHONY: run
run: build
	./Mimir

.PHONY: proto
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative proto/*.proto
