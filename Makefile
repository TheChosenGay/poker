build:
	@go build -o bin/poker
	@chmod +x bin/poker
	
run: build
	@./bin/poker
	
test:
	@go test -v ./...

clear:
	@rm -rf ./bin
	
.PHONY: build test clear