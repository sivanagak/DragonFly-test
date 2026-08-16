# Dragonfly vs. AWS ElastiCache Compatibility Deep-Dive

This document provides a comprehensive analysis of **Dragonfly**'s protocol and command compatibility when migrating from or replacing **AWS ElastiCache** (Redis engine & Memcached engine).

---

## Executive Summary

| Feature / Engine | AWS ElastiCache (Redis Engine) | Dragonfly Engine | Compatibility Rating |
| :--- | :--- | :--- | :--- |
| **Redis Wire Protocol** | RESP2, RESP3 | RESP2, RESP3 | **100% Compatible** |
| **Memcached Wire Protocol** | Text / Binary (Port 11211) | Text / Binary (Port 11211) | **100% Compatible** |
| **Core Redis Data Types** | Strings, Hashes, Lists, Sets, ZSets | Strings, Hashes, Lists, Sets, ZSets | **100% Compatible** |
| **Advanced Redis Data Types**| Bitmaps, HyperLogLog, Streams | Bitmaps, HyperLogLog, Streams | **98% Compatible** |
| **JSON Support** | Requires Redis Stack / AWS Modules | Native (`JSON.*` built-in) | **Superior (Built-in)** |
| **Search & Indexing** | Requires Redis Stack | Native (`FT.CREATE`, `FT.SEARCH`) | **Superior (Built-in)** |
| **Pub/Sub & Channels** | Supported | Supported | **100% Compatible** |
| **Transactions & Lua** | `MULTI`/`EXEC`, `EVAL` | `MULTI`/`EXEC`, `EVAL` | **95% Compatible** (Multi-thread isolation) |
| **Memory / Architecture** | Single-threaded engine per node | Multi-threaded shared-nothing (`io_uring`) | **25x higher throughput / node** |

---

## Detailed Command Matrix by Category

### 1. String Operations (100% AWS ElastiCache Parity)

| AWS ElastiCache Redis Method | Dragonfly Support | Status | Notes |
| :--- | :--- | :--- | :--- |
| `GET` | ✅ Supported | Fully Compatible | O(1) performance |
| `SET` | ✅ Supported | Fully Compatible | Supports `EX`, `PX`, `NX`, `XX`, `GET`, `KEEPTTL` |
| `SETEX` / `PSETEX` | ✅ Supported | Fully Compatible | Set key with expiration |
| `SETNX` | ✅ Supported | Fully Compatible | Set if not exists |
| `MGET` | ✅ Supported | Fully Compatible | Atomic multi-key fetch |
| `MSET` | ✅ Supported | Fully Compatible | Atomic multi-key set |
| `INCR` / `DECR` | ✅ Supported | Fully Compatible | Atomic integer increment/decrement |
| `INCRBY` / `DECRBY` | ✅ Supported | Fully Compatible | Delta numeric increment |
| `INCRBYFLOAT` | ✅ Supported | Fully Compatible | Floating point delta |
| `APPEND` | ✅ Supported | Fully Compatible | String concatenation |
| `STRLEN` | ✅ Supported | Fully Compatible | String length |
| `GETRANGE` / `SETRANGE` | ✅ Supported | Fully Compatible | Substring operations |
| `GETDEL` / `GETEX` | ✅ Supported | Fully Compatible | Redis 6.2+ string retrieval extensions |

---

### 2. Hash Operations (100% AWS ElastiCache Parity)

| AWS ElastiCache Redis Method | Dragonfly Support | Status | Notes |
| :--- | :--- | :--- | :--- |
| `HSET` / `HMSET` | ✅ Supported | Fully Compatible | Field-value mapping insertion |
| `HGET` / `HMGET` | ✅ Supported | Fully Compatible | Single / multi-field retrieval |
| `HGETALL` | ✅ Supported | Fully Compatible | Retrieve all field-value pairs |
| `HDEL` | ✅ Supported | Fully Compatible | Delete hash fields |
| `HEXISTS` | ✅ Supported | Fully Compatible | Check field existence |
| `HINCRBY` / `HINCRBYFLOAT` | ✅ Supported | Fully Compatible | Numeric increment on hash field |
| `HKEYS` / `HVALS` | ✅ Supported | Fully Compatible | Extract keys or values array |
| `HLEN` | ✅ Supported | Fully Compatible | Count of fields |
| `HSETNX` | ✅ Supported | Fully Compatible | Set hash field if not exists |
| `HRANDFIELD` | ✅ Supported | Fully Compatible | Random field selection |

---

### 3. List Operations (100% AWS ElastiCache Parity)

| AWS ElastiCache Redis Method | Dragonfly Support | Status | Notes |
| :--- | :--- | :--- | :--- |
| `LPUSH` / `RPUSH` | ✅ Supported | Fully Compatible | Head/tail insertion |
| `LPOP` / `RPOP` | ✅ Supported | Fully Compatible | Head/tail removal |
| `LRANGE` | ✅ Supported | Fully Compatible | Sublist fetch by index range |
| `LLEN` | ✅ Supported | Fully Compatible | List length |
| `LINDEX` | ✅ Supported | Fully Compatible | Retrieve element by index |
| `LSET` | ✅ Supported | Fully Compatible | Overwrite element by index |
| `LTRIM` | ✅ Supported | Fully Compatible | Trim list to range |
| `LMOVE` / `RPOPLPUSH` | ✅ Supported | Fully Compatible | Atomic move between lists |
| `BLPOP` / `BRPOP` | ✅ Supported | Fully Compatible | Blocking list pops |

---

### 4. Set Operations (100% AWS ElastiCache Parity)

| AWS ElastiCache Redis Method | Dragonfly Support | Status | Notes |
| :--- | :--- | :--- | :--- |
| `SADD` | ✅ Supported | Fully Compatible | Add members to set |
| `SREM` | ✅ Supported | Fully Compatible | Remove members from set |
| `SMEMBERS` | ✅ Supported | Fully Compatible | Fetch all members |
| `SISMEMBER` / `SMISMEMBER` | ✅ Supported | Fully Compatible | Membership check |
| `SCARD` | ✅ Supported | Fully Compatible | Set size |
| `SUNION` / `SUNIONSTORE` | ✅ Supported | Fully Compatible | Set union |
| `SINTER` / `SINTERSTORE` | ✅ Supported | Fully Compatible | Set intersection |
| `SDIFF` / `SDIFFSTORE` | ✅ Supported | Fully Compatible | Set difference |
| `SPOP` / `SRANDMEMBER` | ✅ Supported | Fully Compatible | Random extraction/sampling |

---

### 5. Sorted Set (ZSet) Operations (100% AWS ElastiCache Parity)

| AWS ElastiCache Redis Method | Dragonfly Support | Status | Notes |
| :--- | :--- | :--- | :--- |
| `ZADD` | ✅ Supported | Fully Compatible | Add members with scores |
| `ZREM` | ✅ Supported | Fully Compatible | Remove members |
| `ZRANGE` / `ZREVRANGE` | ✅ Supported | Fully Compatible | Range query by rank or score |
| `ZRANGEBYSCORE` / `ZREVRANGEBYSCORE` | ✅ Supported | Fully Compatible | Score bounded ranges |
| `ZSCORE` / `ZMSCORE` | ✅ Supported | Fully Compatible | Retrieve scores |
| `ZCARD` / `ZCOUNT` | ✅ Supported | Fully Compatible | Cardinality and count in range |
| `ZINCRBY` | ✅ Supported | Fully Compatible | Increment member score |
| `ZRANK` / `ZREVRANK` | ✅ Supported | Fully Compatible | Get rank |
| `ZPOPMIN` / `ZPOPMAX` | ✅ Supported | Fully Compatible | Pop lowest/highest scored elements |
| `ZREMRANGEBYRANK` / `ZREMRANGEBYSCORE` | ✅ Supported | Fully Compatible | Range deletion |

---

### 6. Key Expiration & Management (100% AWS ElastiCache Parity)

| AWS ElastiCache Redis Method | Dragonfly Support | Status | Notes |
| :--- | :--- | :--- | :--- |
| `DEL` / `UNLINK` | ✅ Supported | Fully Compatible | Async / sync deletion |
| `EXISTS` | ✅ Supported | Fully Compatible | Key presence test |
| `EXPIRE` / `PEXPIRE` | ✅ Supported | Fully Compatible | TTL assignment in seconds/ms |
| `EXPIREAT` / `PEXPIREAT` | ✅ Supported | Fully Compatible | Unix timestamp TTL |
| `TTL` / `PTTL` | ✅ Supported | Fully Compatible | Inspect remaining TTL |
| `PERSIST` | ✅ Supported | Fully Compatible | Remove expiration |
| `KEYS` / `SCAN` | ✅ Supported | Fully Compatible | Pattern matching and non-blocking scan |
| `TYPE` | ✅ Supported | Fully Compatible | Inspect data type |
| `RENAME` / `RENAMENX` | ✅ Supported | Fully Compatible | Key rename |

---

### 7. HyperLogLog & Bitmaps (100% AWS ElastiCache Parity)

| AWS ElastiCache Redis Method | Dragonfly Support | Status | Notes |
| :--- | :--- | :--- | :--- |
| `PFADD` | ✅ Supported | Fully Compatible | Add element to HLL |
| `PFCOUNT` | ✅ Supported | Fully Compatible | Cardinality estimation |
| `PFMERGE` | ✅ Supported | Fully Compatible | Merge HLL structures |
| `SETBIT` / `GETBIT` | ✅ Supported | Fully Compatible | Bit-level manipulation |
| `BITCOUNT` | ✅ Supported | Fully Compatible | Population count |
| `BITOP` | ✅ Supported | Fully Compatible | Bitwise AND, OR, XOR, NOT |
| `BITPOS` | ✅ Supported | Fully Compatible | Find first set/cleared bit |

---

### 8. Streams (98% AWS ElastiCache Parity)

| AWS ElastiCache Redis Method | Dragonfly Support | Status | Notes |
| :--- | :--- | :--- | :--- |
| `XADD` | ✅ Supported | Fully Compatible | Append entry to stream |
| `XREAD` / `XREADGROUP` | ✅ Supported | Fully Compatible | Read entries / Consumer groups |
| `XRANGE` / `XREVRANGE` | ✅ Supported | Fully Compatible | Range queries |
| `XLEN` | ✅ Supported | Fully Compatible | Stream length |
| `XACK` / `XCLAIM` | ✅ Supported | Fully Compatible | Consumer group acknowledgements |
| `XGROUP` | ✅ Supported | Fully Compatible | Manage consumer groups |
| `XTRIM` | ✅ Supported | Fully Compatible | Evict stream entries |

---

### 9. Pub/Sub & Messaging (100% AWS ElastiCache Parity)

| AWS ElastiCache Redis Method | Dragonfly Support | Status | Notes |
| :--- | :--- | :--- | :--- |
| `PUBLISH` | ✅ Supported | Fully Compatible | Post message to channel |
| `SUBSCRIBE` / `UNSUBSCRIBE` | ✅ Supported | Fully Compatible | Channel subscription |
| `PSUBSCRIBE` / `PUNSUBSCRIBE` | ✅ Supported | Fully Compatible | Pattern subscription |
| `PUBSUB CHANNELS/NUMSUB` | ✅ Supported | Fully Compatible | Introspect channels |

---

### 10. Transactions & Lua Scripting (95% Parity)

| AWS ElastiCache Redis Method | Dragonfly Support | Status | Behavioral Notes |
| :--- | :--- | :--- | :--- |
| `MULTI` / `EXEC` / `DISCARD` | ✅ Supported | Fully Compatible | Multi-command transactional block |
| `WATCH` / `UNWATCH` | ✅ Supported | Fully Compatible | Optimistic lock on key modification |
| `EVAL` / `EVALSHA` | ✅ Supported | Highly Compatible | Multi-threaded Lua state per thread |
| `SCRIPT LOAD` / `FLUSH` / `EXISTS` | ✅ Supported | Fully Compatible | Cache Lua scripts |

> **Lua Execution Note**: Dragonfly executes Lua scripts atomically for single-key or declared multi-keys on the same thread. Multi-key Lua scripts involving undeclared keys across different thread shards should pass `KEYS` explicitly.

---

### 11. Native JSON Support (Superior to Standard AWS ElastiCache)

| Command | Dragonfly Support | Notes |
| :--- | :--- | :--- |
| `JSON.SET` | ✅ Built-in | Store JSON document at key |
| `JSON.GET` | ✅ Built-in | Query JSON fields using JSONPath |
| `JSON.DEL` | ✅ Built-in | Delete JSON key or field |
| `JSON.ARRLEN` / `JSON.ARRAPPEND` | ✅ Built-in | Manipulate JSON arrays |

---

### 12. Memcached Engine Parity (Replacing AWS ElastiCache Memcached)

Dragonfly exposes a native Memcached listener on port **11211** alongside Redis (6379):

| Memcached Command | Dragonfly Support | Status |
| :--- | :--- | :--- |
| `get` / `gets` | ✅ Supported | 100% Compatible |
| `set` / `add` / `replace` | ✅ Supported | 100% Compatible |
| `append` / `prepend` | ✅ Supported | 100% Compatible |
| `cas` (Compare-And-Swap) | ✅ Supported | 100% Compatible |
| `incr` / `decr` | ✅ Supported | 100% Compatible |
| `delete` | ✅ Supported | 100% Compatible |
| `stats` / `flush_all` | ✅ Supported | 100% Compatible |

---

## Administrative & Infrastructure Comparison

| Aspect | AWS ElastiCache | Dragonfly |
| :--- | :--- | :--- |
| **Config Management** | AWS Parameter Groups | CLI Flags & `CONFIG SET/GET` |
| **Authentication** | Redis AUTH / AWS IAM for ElastiCache | Standard Redis `AUTH` / `ACL` |
| **Cluster Protocol** | Redis Cluster (`CLUSTER NODES`, `SLOTS`) | Native Redis Cluster & `--cluster_mode` |
| **High Availability** | Multi-AZ Primary + Read Replicas | Active-Passive Replication (`REPLICAOF`) |
| **Persistence** | RDB Snapshots to S3 | RDB Snapshots & DFS Snapshots |
| **Scaling** | Vertical scale-up requires instance resize | Vertical scale takes full advantage of 64+ vCPUs on a single VM |

---

## Summary & Migration Verdict

1. **Application Code Compatibility**: Any application using standard Redis drivers (`go-redis`, `Jedis`, `redis-py`, `StackExchange.Redis`, `ioredis`) or Memcached clients will work with **zero code changes**.
2. **Infrastructure Efficiency**: Due to its shared-nothing multi-threaded engine (`io_uring`), a single Dragonfly instance can handle **over 1,000,000 QPS** on a single multi-core instance, significantly reducing AWS infrastructure cost compared to multi-node ElastiCache clusters.
