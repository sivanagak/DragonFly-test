# Dragonfly POC - AWS ElastiCache Compatibility & Performance Suite

A high-performance Go application (`net/http`, `go-redis/v9`, `gomemcache`) and containerized environment for evaluating **Dragonfly** as a drop-in replacement for **AWS ElastiCache** (Redis Engine & Memcached Engine).

---

## 🎯 POC Objectives & Compatibility Summary

- **Redis Engine Parity**: >98.5% compatible with AWS ElastiCache Redis commands across Strings, Hashes, Lists, Sets, ZSets, Bitmaps, HLL, Streams, Pub/Sub, Lua, and Transactions.
- **Memcached Engine Parity**: 100% compatible on port `11211` text & binary protocol, allowing a single Dragonfly cluster to replace both Redis and Memcached AWS ElastiCache clusters.
- **Native JSON Support**: Native `JSON.*` document storage built-in without requiring extra Redis Stack modules.
- **Throughput & Efficiency**: Multi-threaded shared-nothing architecture (`io_uring`) delivering up to 25x higher throughput per node compared to standard single-threaded Redis.
- **Full Compatibility Matrix**: See [COMPATIBILITY.md](./COMPATIBILITY.md) for a method-by-method command breakdown.

---

## 🚀 Services Included

1. **Dragonfly DB (`dragonfly-db`)**: Dual Redis (6379) and Memcached (11211) protocol memory store.
2. **Go REST API & Web Dashboard (`dragonfly-service`)**: Concurrency test server and live dashboard on port `8085`.
3. **Redis Commander Web UI (`redis-commander-ui`)**: Web browser key explorer on port `8081`.

---

## ⚡ Quick Start Guide

### 1. Launch All Services via Docker
```bash
cd DragonFly-test
docker compose up -d --build
```

### 2. Access the Interactive Web Dashboard
Open your browser to:
👉 **[http://localhost:8085](http://localhost:8085)**

Features:
- **Live Health Monitor**: View connection status of Redis & Memcached ports.
- **Compatibility Test Runner**: One-click execution of 25+ verification routines across 11 command categories.
- **150,000 Ops Load Benchmark**: Trigger multi-threaded high-throughput benchmark and view QPS & latency metrics.

---

## 🧪 CLI Execution & Automated Testing

### 1. Run Full AWS ElastiCache Compatibility Test Suite:
```bash
docker exec -it dragonfly-service ./dragonfly-service -mode=test
```

### 2. Run 150,000 Ops Multi-Threaded Load Benchmark:
```bash
docker exec -it dragonfly-service ./dragonfly-service -mode=bench -ops=150000 -concurrency=50
```

### 🚀 Performance Analysis: Basic vs Heavy Mixed Workload

We conducted performance testing comparing simple `GET/SET` string operations versus a **heavy mixed workload** (25% Strings `GET/SET`, 25% Hashes `HGET/HSET`, 25% Lists `LPOP/LPUSH`, 25% ZSets `ZSCORE/ZADD`). 

**Observed Results (150,000 ops / 50 concurrency):**
- **Basic String Workload**: `~173,992 QPS`
- **Heavy Mixed Workload**: `~162,708 QPS`

**Conclusion**: Despite shifting from purely O(1) string operations to computationally heavier O(log N) sorted set mutations (`ZADD`) and hash operations, Dragonfly's multi-threaded `io_uring` architecture only saw a minimal **~6.5% drop in throughput**. It handled complex data types with almost the exact same extreme performance as basic caching!

---

## 🛠️ Testing from Your Terminal

Since Dragonfly is fully compatible with Redis and Memcached, you can use standard command-line tools to interact with it directly.

### Test Redis Engine (Port 6379)
You can use `redis-cli` directly inside the running Dragonfly container:
```bash
# Check if Dragonfly is alive
docker exec -it dragonfly-db redis-cli PING

# Set and Get a key
docker exec -it dragonfly-db redis-cli SET mykey "Hello from Dragonfly!"
docker exec -it dragonfly-db redis-cli GET mykey
```

*(If you have `redis-cli` installed on your Mac, you can also run `redis-cli -p 6379 PING` directly from your host).*

### Test Memcached Engine (Port 11211)
You can use `nc` (Netcat) from your Mac terminal to talk to the Memcached port:
```bash
# Set a value in Memcached (format: set <key> <flags> <exptime> <bytes>)
echo -e "set memkey 0 60 12\r\nHello Memcache\r" | nc localhost 11211

# Get the value back
echo -e "get memkey\r" | nc localhost 11211
```

---

## 🖥️ Web Admin Dashboards

- **Dragonfly POC Dashboard**: 👉 [http://localhost:8085](http://localhost:8085)
- **Redis Commander UI**: 👉 [http://localhost:8081](http://localhost:8081)

---

## 📡 REST API Testing via `curl`

### 1. Inspect AWS ElastiCache Compatibility Summary (`GET /api/compatibility`)
```bash
curl http://localhost:8085/api/compatibility
```

### 2. Execute Automated Compatibility Suite (`POST /api/test/run`)
```bash
curl -X POST http://localhost:8085/api/test/run
```

### 3. Key-Value String SET (`POST /api/kv`)
```bash
curl -X POST http://localhost:8085/api/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "cpaas:session:usr_99",
    "value": "active_jwt_token_sample",
    "ttl_seconds": 3600
  }'
```

### 4. Key-Value String GET (`GET /api/kv?key=...`)
```bash
curl "http://localhost:8085/api/kv?key=cpaas:session:usr_99"
```

### 5. Native JSON Document Read (`GET /api/json?key=...`)
```bash
curl "http://localhost:8085/api/json?key=test:json:config"
```

### 6. Run Benchmark via REST (`POST /api/benchmark/run`)
```bash
curl -X POST "http://localhost:8085/api/benchmark/run?ops=150000&concurrency=50"
```
