# search-engine

Sharded full-text search engine in Go. It uses Bleve for indexing.

## Layout
- shard, shardindexer, shardserver: shard storage, indexing, and serving.
- coordinator: fans out queries to shards and caches results.
- fetchwiki, indexer, search, server: single-node tools.
- makequeries, load.js: load test tools.

## Rules
- Use TDD. Keep 100% test coverage of new code.
- Do not commit to main. Branch from develop.
