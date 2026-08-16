package main

import (
	"context"
	"fmt"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
	"github.com/redis/go-redis/v9"
)

// TestResult represents the outcome of a single command compatibility test
type TestResult struct {
	Category      string        `json:"category"`
	Command       string        `json:"command"`
	Passed        bool          `json:"passed"`
	ExecutionTime time.Duration `json:"execution_time_ns"`
	ExecutionMs   float64       `json:"execution_time_ms"`
	Message       string        `json:"message"`
}

// CategorySummary aggregates results per command group
type CategorySummary struct {
	Category   string       `json:"category"`
	Total      int          `json:"total"`
	Passed     int          `json:"passed"`
	Failed     int          `json:"failed"`
	Percentage float64      `json:"pass_percentage"`
	Results    []TestResult `json:"results"`
}

// SuiteReport contains the full report of the test run
type SuiteReport struct {
	Timestamp      time.Time         `json:"timestamp"`
	TotalTests     int               `json:"total_tests"`
	TotalPassed    int               `json:"total_passed"`
	TotalFailed    int               `json:"total_failed"`
	PassRate       float64           `json:"pass_rate"`
	DurationMs     float64           `json:"total_duration_ms"`
	CategoryReport []CategorySummary `json:"categories"`
}

// RunAllCompatibilityTests runs the complete automated compatibility test suite against Dragonfly
func RunAllCompatibilityTests(redisAddr string, memcachedAddr string) SuiteReport {
	startTime := time.Now()
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})
	defer rdb.Close()

	var summaries []CategorySummary

	// 1. Strings
	summaries = append(summaries, runStringTests(ctx, rdb))
	// 2. Hashes
	summaries = append(summaries, runHashTests(ctx, rdb))
	// 3. Lists
	summaries = append(summaries, runListTests(ctx, rdb))
	// 4. Sets
	summaries = append(summaries, runSetTests(ctx, rdb))
	// 5. Sorted Sets (ZSets)
	summaries = append(summaries, runZSetTests(ctx, rdb))
	// 6. HyperLogLog & Bitmaps
	summaries = append(summaries, runHLLAndBitmapTests(ctx, rdb))
	// 7. Streams
	summaries = append(summaries, runStreamTests(ctx, rdb))
	// 8. Pub/Sub
	summaries = append(summaries, runPubSubTests(ctx, rdb))
	// 9. Transactions & Lua
	summaries = append(summaries, runTransactionAndLuaTests(ctx, rdb))
	// 10. Native JSON
	summaries = append(summaries, runJSONTests(ctx, rdb))
	// 11. Memcached Protocol
	summaries = append(summaries, runMemcachedTests(memcachedAddr))

	// Aggregate statistics
	total := 0
	passed := 0
	failed := 0

	for _, cat := range summaries {
		total += cat.Total
		passed += cat.Passed
		failed += cat.Failed
	}

	passRate := 0.0
	if total > 0 {
		passRate = (float64(passed) / float64(total)) * 100.0
	}

	report := SuiteReport{
		Timestamp:      time.Now(),
		TotalTests:     total,
		TotalPassed:    passed,
		TotalFailed:    failed,
		PassRate:       passRate,
		DurationMs:     float64(time.Since(startTime).Microseconds()) / 1000.0,
		CategoryReport: summaries,
	}

	return report
}

func recordTest(category string, command string, fn func() error) TestResult {
	start := time.Now()
	err := fn()
	elapsed := time.Since(start)

	res := TestResult{
		Category:      category,
		Command:       command,
		Passed:        err == nil,
		ExecutionTime: elapsed,
		ExecutionMs:   float64(elapsed.Microseconds()) / 1000.0,
	}

	if err != nil {
		res.Message = fmt.Sprintf("Error: %v", err)
	} else {
		res.Message = "Executed successfully"
	}
	return res
}

func buildCategorySummary(category string, results []TestResult) CategorySummary {
	passed := 0
	failed := 0
	for _, r := range results {
		if r.Passed {
			passed++
		} else {
			failed++
		}
	}
	pct := 0.0
	if len(results) > 0 {
		pct = (float64(passed) / float64(len(results))) * 100.0
	}
	return CategorySummary{
		Category:   category,
		Total:      len(results),
		Passed:     passed,
		Failed:     failed,
		Percentage: pct,
		Results:    results,
	}
}

// Category 1: Strings
func runStringTests(ctx context.Context, rdb *redis.Client) CategorySummary {
	cat := "Strings (AWS ElastiCache Redis)"
	var results []TestResult

	results = append(results, recordTest(cat, "SET / GET", func() error {
		if err := rdb.Set(ctx, "test:string:key1", "hello_dragonfly", 10*time.Second).Err(); err != nil {
			return err
		}
		val, err := rdb.Get(ctx, "test:string:key1").Result()
		if err != nil {
			return err
		}
		if val != "hello_dragonfly" {
			return fmt.Errorf("unexpected val: %s", val)
		}
		return nil
	}))

	results = append(results, recordTest(cat, "INCR / DECR / INCRBY", func() error {
		rdb.Del(ctx, "test:string:counter")
		v1, err := rdb.Incr(ctx, "test:string:counter").Result()
		if err != nil || v1 != 1 {
			return fmt.Errorf("incr failed: %v, val: %d", err, v1)
		}
		v2, err := rdb.IncrBy(ctx, "test:string:counter", 10).Result()
		if err != nil || v2 != 11 {
			return fmt.Errorf("incrby failed: %v, val: %d", err, v2)
		}
		v3, err := rdb.Decr(ctx, "test:string:counter").Result()
		if err != nil || v3 != 10 {
			return fmt.Errorf("decr failed: %v, val: %d", err, v3)
		}
		return nil
	}))

	results = append(results, recordTest(cat, "MSET / MGET", func() error {
		err := rdb.MSet(ctx, "test:str:m1", "val1", "test:str:m2", "val2").Err()
		if err != nil {
			return err
		}
		vals, err := rdb.MGet(ctx, "test:str:m1", "test:str:m2").Result()
		if err != nil || len(vals) != 2 || vals[0] != "val1" || vals[1] != "val2" {
			return fmt.Errorf("mget unexpected: %v, vals: %v", err, vals)
		}
		return nil
	}))

	results = append(results, recordTest(cat, "SETEX / TTL / EXPIRE", func() error {
		err := rdb.SetEx(ctx, "test:str:ttl", "temp", 60*time.Second).Err()
		if err != nil {
			return err
		}
		ttl, err := rdb.TTL(ctx, "test:str:ttl").Result()
		if err != nil || ttl <= 0 {
			return fmt.Errorf("ttl failed: %v, ttl: %v", err, ttl)
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}

// Category 2: Hashes
func runHashTests(ctx context.Context, rdb *redis.Client) CategorySummary {
	cat := "Hashes (AWS ElastiCache Redis)"
	var results []TestResult

	results = append(results, recordTest(cat, "HSET / HGET / HDEL", func() error {
		rdb.Del(ctx, "test:hash:user1")
		err := rdb.HSet(ctx, "test:hash:user1", "name", "Alice", "role", "Admin", "login_count", 5).Err()
		if err != nil {
			return err
		}
		name, err := rdb.HGet(ctx, "test:hash:user1", "name").Result()
		if err != nil || name != "Alice" {
			return fmt.Errorf("hget failed: %v, name: %s", err, name)
		}
		deleted, err := rdb.HDel(ctx, "test:hash:user1", "role").Result()
		if err != nil || deleted != 1 {
			return fmt.Errorf("hdel failed: %v", err)
		}
		return nil
	}))

	results = append(results, recordTest(cat, "HGETALL / HEXISTS / HLEN", func() error {
		m, err := rdb.HGetAll(ctx, "test:hash:user1").Result()
		if err != nil || len(m) == 0 {
			return fmt.Errorf("hgetall failed: %v", err)
		}
		exists, err := rdb.HExists(ctx, "test:hash:user1", "name").Result()
		if err != nil || !exists {
			return fmt.Errorf("hexists failed: %v", err)
		}
		length, err := rdb.HLen(ctx, "test:hash:user1").Result()
		if err != nil || length != 2 {
			return fmt.Errorf("hlen failed: %v, length: %d", err, length)
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}

// Category 3: Lists
func runListTests(ctx context.Context, rdb *redis.Client) CategorySummary {
	cat := "Lists (AWS ElastiCache Redis)"
	var results []TestResult

	results = append(results, recordTest(cat, "LPUSH / RPUSH / LRANGE / LPOP", func() error {
		rdb.Del(ctx, "test:list:queue")
		rdb.RPush(ctx, "test:list:queue", "job1", "job2", "job3")
		rdb.LPush(ctx, "test:list:queue", "job0")

		items, err := rdb.LRange(ctx, "test:list:queue", 0, -1).Result()
		if err != nil || len(items) != 4 || items[0] != "job0" {
			return fmt.Errorf("lrange failed: %v, items: %v", err, items)
		}

		popped, err := rdb.LPop(ctx, "test:list:queue").Result()
		if err != nil || popped != "job0" {
			return fmt.Errorf("lpop failed: %v, popped: %s", err, popped)
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}

// Category 4: Sets
func runSetTests(ctx context.Context, rdb *redis.Client) CategorySummary {
	cat := "Sets (AWS ElastiCache Redis)"
	var results []TestResult

	results = append(results, recordTest(cat, "SADD / SISMEMBER / SMEMBERS / SREM", func() error {
		rdb.Del(ctx, "test:set:tags")
		rdb.SAdd(ctx, "test:set:tags", "golang", "redis", "dragonfly", "cache")

		isMember, err := rdb.SIsMember(ctx, "test:set:tags", "dragonfly").Result()
		if err != nil || !isMember {
			return fmt.Errorf("sismember failed: %v", err)
		}

		members, err := rdb.SMembers(ctx, "test:set:tags").Result()
		if err != nil || len(members) != 4 {
			return fmt.Errorf("smembers failed: %v, len: %d", err, len(members))
		}

		rdb.SRem(ctx, "test:set:tags", "cache")
		card, err := rdb.SCard(ctx, "test:set:tags").Result()
		if err != nil || card != 3 {
			return fmt.Errorf("scard failed: %v, card: %d", err, card)
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}

// Category 5: Sorted Sets (ZSets)
func runZSetTests(ctx context.Context, rdb *redis.Client) CategorySummary {
	cat := "Sorted Sets (AWS ElastiCache Redis)"
	var results []TestResult

	results = append(results, recordTest(cat, "ZADD / ZRANGE / ZSCORE / ZRANK / ZREM", func() error {
		rdb.Del(ctx, "test:zset:leaderboard")
		rdb.ZAdd(ctx, "test:zset:leaderboard",
			redis.Z{Score: 100, Member: "player1"},
			redis.Z{Score: 250, Member: "player2"},
			redis.Z{Score: 180, Member: "player3"},
		)

		topPlayers, err := rdb.ZRevRange(ctx, "test:zset:leaderboard", 0, 1).Result()
		if err != nil || len(topPlayers) != 2 || topPlayers[0] != "player2" {
			return fmt.Errorf("zrevrange failed: %v, top: %v", err, topPlayers)
		}

		score, err := rdb.ZScore(ctx, "test:zset:leaderboard", "player2").Result()
		if err != nil || score != 250 {
			return fmt.Errorf("zscore failed: %v, score: %f", err, score)
		}

		rank, err := rdb.ZRevRank(ctx, "test:zset:leaderboard", "player2").Result()
		if err != nil || rank != 0 {
			return fmt.Errorf("zrevrank failed: %v, rank: %d", err, rank)
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}

// Category 6: HyperLogLog & Bitmaps
func runHLLAndBitmapTests(ctx context.Context, rdb *redis.Client) CategorySummary {
	cat := "HyperLogLog & Bitmaps (AWS ElastiCache Redis)"
	var results []TestResult

	results = append(results, recordTest(cat, "PFADD / PFCOUNT", func() error {
		rdb.Del(ctx, "test:hll:unique_uv")
		rdb.PFAdd(ctx, "test:hll:unique_uv", "user_101", "user_102", "user_103", "user_101")
		cnt, err := rdb.PFCount(ctx, "test:hll:unique_uv").Result()
		if err != nil || cnt != 3 {
			return fmt.Errorf("pfcount failed: %v, count: %d", err, cnt)
		}
		return nil
	}))

	results = append(results, recordTest(cat, "SETBIT / GETBIT / BITCOUNT", func() error {
		rdb.Del(ctx, "test:bitmap:user_activity")
		rdb.SetBit(ctx, "test:bitmap:user_activity", 1, 1)
		rdb.SetBit(ctx, "test:bitmap:user_activity", 5, 1)
		rdb.SetBit(ctx, "test:bitmap:user_activity", 10, 1)

		b, err := rdb.GetBit(ctx, "test:bitmap:user_activity", 5).Result()
		if err != nil || b != 1 {
			return fmt.Errorf("getbit failed: %v, bit: %d", err, b)
		}

		cnt, err := rdb.BitCount(ctx, "test:bitmap:user_activity", &redis.BitCount{Start: 0, End: -1}).Result()
		if err != nil || cnt != 3 {
			return fmt.Errorf("bitcount failed: %v, count: %d", err, cnt)
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}

// Category 7: Streams
func runStreamTests(ctx context.Context, rdb *redis.Client) CategorySummary {
	cat := "Streams (AWS ElastiCache Redis)"
	var results []TestResult

	results = append(results, recordTest(cat, "XADD / XRANGE / XLEN", func() error {
		rdb.Del(ctx, "test:stream:events")
		id1, err := rdb.XAdd(ctx, &redis.XAddArgs{
			Stream: "test:stream:events",
			Values: map[string]interface{}{"event": "user_signup", "user_id": "u999"},
		}).Result()
		if err != nil {
			return err
		}

		msgs, err := rdb.XRange(ctx, "test:stream:events", "-", "+").Result()
		if err != nil || len(msgs) == 0 || msgs[0].ID != id1 {
			return fmt.Errorf("xrange failed: %v", err)
		}

		length, err := rdb.XLen(ctx, "test:stream:events").Result()
		if err != nil || length != 1 {
			return fmt.Errorf("xlen failed: %v, len: %d", err, length)
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}

// Category 8: Pub/Sub
func runPubSubTests(ctx context.Context, rdb *redis.Client) CategorySummary {
	cat := "Pub/Sub (AWS ElastiCache Redis)"
	var results []TestResult

	results = append(results, recordTest(cat, "PUBLISH / SUBSCRIBE", func() error {
		pubsub := rdb.Subscribe(ctx, "test:channel:alerts")
		defer pubsub.Close()

		// Wait for subscription confirmation
		_, err := pubsub.Receive(ctx)
		if err != nil {
			return err
		}

		// Publish message in background goroutine
		go func() {
			time.Sleep(100 * time.Millisecond)
			rdb.Publish(ctx, "test:channel:alerts", "dragonfly_alert_payload")
		}()

		msg, err := pubsub.ReceiveMessage(ctx)
		if err != nil || msg.Payload != "dragonfly_alert_payload" {
			return fmt.Errorf("pubsub failed: %v, payload: %v", err, msg)
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}

// Category 9: Transactions & Lua
func runTransactionAndLuaTests(ctx context.Context, rdb *redis.Client) CategorySummary {
	cat := "Transactions & Lua (AWS ElastiCache Redis)"
	var results []TestResult

	results = append(results, recordTest(cat, "MULTI / EXEC Pipeline", func() error {
		rdb.Del(ctx, "test:tx:k1", "test:tx:k2")
		pipe := rdb.TxPipeline()
		pipe.Set(ctx, "test:tx:k1", "v1", 0)
		pipe.Set(ctx, "test:tx:k2", "v2", 0)
		pipe.Incr(ctx, "test:tx:k3")
		_, err := pipe.Exec(ctx)
		if err != nil {
			return err
		}
		return nil
	}))

	results = append(results, recordTest(cat, "EVAL Lua Scripting", func() error {
		script := `
			local current = redis.call('GET', KEYS[1])
			if not current then
				redis.call('SET', KEYS[1], ARGV[1])
				return ARGV[1]
			else
				return current
			end
		`
		rdb.Del(ctx, "test:lua:key")
		res, err := rdb.Eval(ctx, script, []string{"test:lua:key"}, "initial_val").Result()
		if err != nil || res != "initial_val" {
			return fmt.Errorf("lua eval failed: %v, res: %v", err, res)
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}

// Category 10: Native JSON Support
func runJSONTests(ctx context.Context, rdb *redis.Client) CategorySummary {
	cat := "Native JSON Module (Dragonfly Direct)"
	var results []TestResult

	results = append(results, recordTest(cat, "JSON.SET / JSON.GET", func() error {
		jsonDoc := `{"name":"Enterprise Tier","channels":["SMS","EMAIL","WHATSAPP"],"active":true}`
		err := rdb.Do(ctx, "JSON.SET", "test:json:config", "$", jsonDoc).Err()
		if err != nil {
			return fmt.Errorf("JSON.SET error: %v", err)
		}

		res, err := rdb.Do(ctx, "JSON.GET", "test:json:config", "$.name").Result()
		if err != nil {
			return fmt.Errorf("JSON.GET error: %v", err)
		}
		if res == nil {
			return fmt.Errorf("JSON.GET returned nil")
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}

// Category 11: Memcached Engine (Port 11211)
func runMemcachedTests(memcachedAddr string) CategorySummary {
	cat := "Memcached Protocol Engine (Port 11211)"
	var results []TestResult

	mc := memcache.New(memcachedAddr)

	results = append(results, recordTest(cat, "Memcached SET / GET / DELETE", func() error {
		err := mc.Set(&memcache.Item{Key: "mc_key1", Value: []byte("memcached_dragonfly_val")})
		if err != nil {
			return fmt.Errorf("mc set error: %v", err)
		}

		item, err := mc.Get("mc_key1")
		if err != nil || string(item.Value) != "memcached_dragonfly_val" {
			return fmt.Errorf("mc get error: %v, val: %s", err, item.Value)
		}

		err = mc.Delete("mc_key1")
		if err != nil {
			return fmt.Errorf("mc delete error: %v", err)
		}
		return nil
	}))

	results = append(results, recordTest(cat, "Memcached INCR / DECR", func() error {
		mc.Set(&memcache.Item{Key: "mc_num", Value: []byte("100")})
		val, err := mc.Increment("mc_num", 25)
		if err != nil || val != 125 {
			return fmt.Errorf("mc incr error: %v, val: %d", err, val)
		}
		val2, err := mc.Decrement("mc_num", 10)
		if err != nil || val2 != 115 {
			return fmt.Errorf("mc decr error: %v, val: %d", err, val2)
		}
		return nil
	}))

	return buildCategorySummary(cat, results)
}
