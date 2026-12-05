# search-engine
Sharded search engine in Go with Bleve

## Architecture

![Architecture: coordinator, etcd, Redis, and shards](docs/architecture.png)

The coordinator finds shards in etcd. Each shard registers itself in etcd. The coordinator sends queries to the shards over HTTP and caches results in Redis.
