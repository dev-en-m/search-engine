# gosearch

A distributed search engine over 10,005 Wikipedia intros.
It splits the data across 8 Bleve shards and ranks results by keywords and by meaning.

```mermaid
flowchart LR
    C[Client] --> K[Coordinator<br/>Go, on the host]
    K --> S[8 Bleve shards<br/>ports 9000-9007]
    K <--> R[(Redis<br/>answer cache)]
    K <--> O[Ollama<br/>all-minilm, on the host]
    S -. register .-> E[(etcd<br/>live-shard list)]
    K -. read .-> E
```

![Architecture: coordinator, etcd, Redis, and shards](docs/architecture.png)

## Requirements

- Go 1.27.1 (see `go.mod`).
- Docker with Compose. The shards, etcd, and Redis run in Docker.
- k6, for the benchmarks only.
- Ollama, installed on the host. Do not run Ollama in Docker.
- `make` and `curl`.

Docker on a Mac cannot use the Apple GPU.
The Docker version of Ollama was about 110 times slower.
It also took port 11434 and hid the native Ollama.
So the compose file has no `ollama` service.

## Quick start

Run all commands from the repo root.

1. Install and start Ollama, then pull the model:
   ```
   brew install ollama
   ollama serve &
   ollama pull all-minilm
   ```
2. Set a contact for the Wikipedia API. Wikimedia requires it. Use your own email or a web page:
   ```
   export WIKI_CONTACT="you@example.com"
   ```
3. Build all data and start Docker. This takes several minutes:
   ```
   make data
   ```
4. Start the coordinator. Keep this terminal open:
   ```
   make run
   ```
5. In a second terminal, search:
   ```
   curl "localhost:8080/search?q=automobile"
   ```

The answer must show `"ranking":"hybrid"` and `"shards_answered":8`.

`make data` runs these steps in this order:

| Step | Command | What it does |
|------|---------|--------------|
| 1 | `make fetch` | Downloads 10,000+ random Wikipedia intros to `articles.jsonl`. |
| 2 | `make index` | Splits the articles into 8 Bleve indexes in `shards/`. |
| 3 | `make queries` | Makes `queries.txt` (200 queries) and `queries_mix.txt` (20,000 queries). |
| 4 | `make up` and `make wait` | Starts the shards, etcd, and Redis in Docker. |
| 5 | `make hotmap` | Asks the live shards which ones hold each query word. Writes `hotmap.json`. |
| 6 | `make vectors` | Turns each article into 384 numbers with Ollama. Writes `vectors.bin`. |

The data is random. Every `make fetch` gives a different set of articles.
Your numbers and your results will differ from ours.

To stop everything, run `make down`.

## How to try it

Hybrid ranking (keywords and meaning):

```
curl "localhost:8080/search?q=automobile"
```

Keyword-only ranking. Stop the coordinator, then restart it with two switches.
`NOCACHE=1` stops Redis from returning the old hybrid answer.

```
NOHYBRID=1 NOCACHE=1 make run
curl "localhost:8080/search?q=automobile"
```

Compare the two lists.
Hybrid ranking can find articles about cars that do not contain the word "automobile".

Other endpoints:

```
curl "localhost:8080/stats"
curl -i "localhost:8080/search?q=volcano"
```

`/stats` shows how many queries went to the shards. The `-i` flag shows the `X-Cache` header (`hit`, `miss`, or `wait-hit`) and the `X-Shards-Asked` header.

## Settings

Set these environment variables when you start the coordinator.

| Variable | Effect |
|----------|--------|
| `ALPHA` | Weight of the keyword score. Default `0.3`. |
| `NOCACHE=1` | Turns the Redis cache off. |
| `NOROUTE=1` | Asks all shards. Ignores `hotmap.json`. |
| `NOHYBRID=1` | Uses keyword ranking only. |
| `WIKI_CONTACT` | Contact for the Wikipedia API. Used by `make fetch`. |

Hybrid score = alpha * keyword + (1 - alpha) * meaning.

The keyword score is tf-idf, the Bleve default. It is not BM25.
Bleve v2.6.4 has BM25 behind `ScoringModel = "bm25"`. This project does not set it.

## Cache

- Store: Redis.
- Key: SHA-256 of the lowercased query.
- Value: gzip JSON.
- Life: 5 minutes.
- Partial answers and keyword-fallback answers live 2 seconds.

If Ollama is down, search still works. The coordinator uses keyword-only ranking.

## Results

All runs: same Mac, k6 on the same machine, 20 users, 10 seconds, closed model.

| Run | QPS | p99 |
|-----|----:|----:|
| one index, no cache (C3) | 27,000 | 2.7 ms |
| 8 shards, no cache (C5) | 1,047 | 209 ms |
| keywords, cache off (C11) | 2,800 | 200 ms |
| meaning on, cache off (C11) | 168 | 154 ms |
| meaning on, cache on, 84% hits (C11) | 1,232 | 122 ms |
| keywords, cache on, 98.7% hits (C11) | 31,205 | 4.5 ms |

![QPS against p99 latency, log scales](docs/qps-vs-p99.svg)

Rebuild the chart with `make chart`.

Ollama alone gave 220 embeds per second.
So Ollama limits the meaning ranking when the cache misses.

The source article we followed claims 8,000 QPS at 28 ms p99.
Its page did not load for us. We did not verify the claim.
We do not show it on the chart.

### Honest limits

- The data is 10,005 short intros.
- k6 and the system share one laptop.
- The best number comes mostly from cache hits.
- Our test does not prove that we beat the article.

To run the benchmarks, start the coordinator, then run `make bench`.
The file `load.js` is the older 200-query test. Run it with `k6 run load.js`.
Use `NOCACHE=1` for the no-cache runs.

## What I learned

- A cache gives the biggest gain. The best run is mostly cache hits.
- Sharding on one machine is slower than one index. It adds network calls and a merge step.
- Meaning ranking costs a lot. Ollama is the limit at 220 embeds per second.
- A short timeout on Ollama and Redis keeps search fast when they fail.
- A lock in Redis makes 200 equal queries at once do only one search.

## Project layout

| Path | Purpose |
|------|---------|
| `fetchwiki` | Downloads articles. |
| `shardindexer`, `shard` | Splits articles into 8 indexes. The `shard` package picks the shard for an ID. |
| `shardserver` | One shard. Serves search and registers in etcd. |
| `coordinator` | Sends a query to the shards, merges, reranks, caches. |
| `embed`, `vectors`, `vectorize` | Ollama client, vector file reader, vector builder. |
| `makequeries`, `makemix`, `shardmap` | Make test queries and `hotmap.json`. |
| `bench.js`, `load.js`, `embedbench.js` | k6 tests. |
| `stampede` | Sends 200 equal queries at once. |
| `chart` | Makes `docs/qps-vs-p99.svg`. |
| `main.go`, `indexer`, `search`, `server`, `bleve-demo`, `leasedemo`, `shardcount`, `embeddemo`, `meaningdemo` | Single-node tools and small demos. |
| `docker-compose.yml`, `Dockerfile.shard` | Shards, etcd, Redis. |

## Troubleshooting

**Port 11434 belongs to Docker.**
Stop the Docker Ollama container, then start the native one.
Check the owner with `lsof -nP -iTCP:11434 -sTCP:LISTEN`.

**The first search says `"ranking":"keyword"`.**
Ollama is cold. The first embed is slow, so the coordinator falls back to keywords.
Wait a few seconds and search again. The fallback answer lives only 2 seconds in the cache.

**`etcd` or Redis is not up.**
With no etcd, the coordinator sees no shards. With no Redis, the cache does nothing and the Redis tests skip.
Run `make up`, then `docker compose ps`.

**Run a command inside a container.**
Use `docker compose exec -T redis redis-cli ping`.
The `-T` flag turns off the terminal. It is needed in scripts.

**`make fetch` says to set WIKI_CONTACT.**
Run `export WIKI_CONTACT="you@example.com"`.

## Data

The data is not in this repo. `make fetch` downloads it from the English Wikipedia API.
Wikipedia text is licensed under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
Each article has a page on `en.wikipedia.org`. Its history lists the authors.
Find any article with `https://en.wikipedia.org/?curid=<id>`. The `id` field in `articles.jsonl` is the page ID.
This project uses only the intro text, and it changes it for search (tokens, vectors).
If you share the data or the indexes, keep the CC BY-SA 4.0 licence and this attribution.

## Licence

The code is under the [MIT licence](LICENSE).
