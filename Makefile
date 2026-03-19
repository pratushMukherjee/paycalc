.PHONY: build test run seed clean

build:
	go build -o bin/paycalc ./cmd/server
	go build -o bin/paycalc-cli ./cmd/cli

test:
	go test ./... -v -count=1

run: build
	./bin/paycalc

seed:
	go run seed/seed.go

clean:
	rm -rf bin/ paycalc.db
