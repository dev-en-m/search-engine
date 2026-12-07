.PHONY: data fetch index queries up wait hotmap vectors run bench test chart down

data: fetch index queries up wait hotmap vectors

fetch:
	go run ./fetchwiki

index:
	go run ./shardindexer

queries:
	go run ./makequeries
	go run ./makemix

up:
	docker compose up -d --build

wait:
	@until curl -sf localhost:9007/count >/dev/null; do sleep 1; done
	@echo "shards are up"

hotmap:
	go run ./shardmap

vectors:
	go run ./vectorize

run:
	go run ./coordinator

bench:
	k6 run bench.js

test:
	go vet ./...
	go test ./...

chart:
	go run ./chart

down:
	docker compose down
