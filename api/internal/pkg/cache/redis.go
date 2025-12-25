package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"ugc/api/internal/pkg/config"

	"github.com/go-redis/redis/v8"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/12/22 09:10
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

var (
	redisMap = make(map[string]*RedisClient)
	mu       sync.RWMutex
	once     sync.Once
)

// RedisClient Redis客户端封装
type RedisClient struct {
	client *redis.Client
}

// InitRedis 单例初始化，只执行一次
func InitRedis(cfgs []config.RedisConfig) error {
	var err error
	once.Do(func() {
		err = initRedis(cfgs)
	})
	return err
}

// 真正初始化逻辑，内部调用
func initRedis(cfgs []config.RedisConfig) error {
	mu.Lock()
	defer mu.Unlock()
	for _, cfg := range cfgs {
		// 如果已经存在，关闭旧连接，避免泄漏
		if oldClient, exists := redisMap[cfg.KeyName]; exists {
			_ = oldClient.Close()
		}

		client := redis.NewClient(&redis.Options{
			Addr: fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			DB:   cfg.DBName,
		})

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := client.Ping(ctx).Err()
		cancel()

		if err != nil {
			client.Close()
			return fmt.Errorf("ping redis [%s] failed: %w", cfg.KeyName, err)
		}

		redisMap[cfg.KeyName] = &RedisClient{client: client}
	}
	return nil
}

// GetRedis 并发安全读取Redis实例，找不到返回 nil
func GetRedis(name string) *RedisClient {
	mu.RLock()
	defer mu.RUnlock()
	return redisMap[name]
}

// CloseAll 关闭所有连接，用于程序退出
func CloseAll() {
	mu.Lock()
	defer mu.Unlock()
	for name, client := range redisMap {
		_ = client.Close()
		delete(redisMap, name)
	}
}

// ==================== String 操作 ====================

// Set 设置键值对
func (r *RedisClient) Set(key string, value interface{}, expiration time.Duration) error {
	ctx := context.Background()
	var val string

	switch v := value.(type) {
	case string:
		val = v
	case []byte:
		val = string(v)
	default:
		bytes, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal value: %w", err)
		}
		val = string(bytes)
	}

	err := r.client.Set(ctx, key, val, expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to set key %s: %w", key, err)
	}
	return nil
}

// Get 获取键值
func (r *RedisClient) Get(key string) (string, error) {
	ctx := context.Background()
	val, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("key %s does not exist", key)
		}
		return "", fmt.Errorf("failed to get key %s: %w", key, err)
	}
	return val, nil
}

// GetBytes 获取字节数据
func (r *RedisClient) GetBytes(key string) ([]byte, error) {
	val, err := r.Get(key)
	if err != nil {
		return nil, err
	}
	return []byte(val), nil
}

// GetObject 获取对象并反序列化
func (r *RedisClient) GetObject(key string, dest interface{}) error {
	val, err := r.Get(key)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(val), dest)
	if err != nil {
		return fmt.Errorf("failed to unmarshal object: %w", err)
	}
	return nil
}

// MSet 批量设置键值对
func (r *RedisClient) MSet(values map[string]interface{}, expiration time.Duration) error {
	ctx := context.Background()

	// 构造参数
	args := make([]interface{}, 0, len(values)*2)
	for key, value := range values {
		args = append(args, key)

		var val string
		switch v := value.(type) {
		case string:
			val = v
		case []byte:
			val = string(v)
		default:
			bytes, err := json.Marshal(value)
			if err != nil {
				return fmt.Errorf("failed to marshal value for key %s: %w", key, err)
			}
			val = string(bytes)
		}
		args = append(args, val)
	}

	err := r.client.MSet(ctx, args...).Err()
	if err != nil {
		return fmt.Errorf("failed to mset: %w", err)
	}

	// 设置过期时间
	for key := range values {
		if expiration > 0 {
			r.client.Expire(ctx, key, expiration)
		}
	}

	return nil
}

// MGet 批量获取键值
func (r *RedisClient) MGet(keys ...string) ([]interface{}, error) {
	ctx := context.Background()
	results, err := r.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to mget: %w", err)
	}
	return results, nil
}

// Incr 将 key 中储存的数字值增一
func (r *RedisClient) Incr(key string) (int64, error) {
	ctx := context.Background()
	result, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to incr key %s: %w", key, err)
	}
	return result, nil
}

// Decr 将 key 中储存的数字值减一
func (r *RedisClient) Decr(key string) (int64, error) {
	ctx := context.Background()
	result, err := r.client.Decr(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to decr key %s: %w", key, err)
	}
	return result, nil
}

// IncrBy 将 key 所储存的值加上指定增量
func (r *RedisClient) IncrBy(key string, value int64) (int64, error) {
	ctx := context.Background()
	result, err := r.client.IncrBy(ctx, key, value).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to incrby key %s: %w", key, err)
	}
	return result, nil
}

// DecrBy 将 key 所储存的值减去指定减量
func (r *RedisClient) DecrBy(key string, value int64) (int64, error) {
	ctx := context.Background()
	result, err := r.client.DecrBy(ctx, key, value).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to decrby key %s: %w", key, err)
	}
	return result, nil
}

// ==================== Key 操作 ====================

// Del 删除键
func (r *RedisClient) Del(keys ...string) error {
	ctx := context.Background()
	err := r.client.Del(ctx, keys...).Err()
	if err != nil {
		return fmt.Errorf("failed to delete keys: %w", err)
	}
	return nil
}

// Exists 检查键是否存在
func (r *RedisClient) Exists(key string) (bool, error) {
	ctx := context.Background()
	count, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check key existence: %w", err)
	}
	return count > 0, nil
}

// Expire 设置过期时间
func (r *RedisClient) Expire(key string, expiration time.Duration) error {
	ctx := context.Background()
	err := r.client.Expire(ctx, key, expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to set expiration for key %s: %w", key, err)
	}
	return nil
}

// TTL 获取剩余过期时间
func (r *RedisClient) TTL(key string) (time.Duration, error) {
	ctx := context.Background()
	ttl, err := r.client.TTL(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get TTL for key %s: %w", key, err)
	}
	return ttl, nil
}

// Persist 移除 key 的过期时间
func (r *RedisClient) Persist(key string) error {
	ctx := context.Background()
	err := r.client.Persist(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to persist key %s: %w", key, err)
	}
	return nil
}

// ==================== Hash 操作 ====================

// HSet 设置哈希字段
func (r *RedisClient) HSet(key, field string, value interface{}) error {
	ctx := context.Background()
	var val string

	switch v := value.(type) {
	case string:
		val = v
	case []byte:
		val = string(v)
	default:
		bytes, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal value: %w", err)
		}
		val = string(bytes)
	}

	err := r.client.HSet(ctx, key, field, val).Err()
	if err != nil {
		return fmt.Errorf("failed to hset key %s field %s: %w", key, field, err)
	}
	return nil
}

// HGet 获取哈希字段
func (r *RedisClient) HGet(key, field string) (string, error) {
	ctx := context.Background()
	val, err := r.client.HGet(ctx, key, field).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("field %s does not exist in hash %s", field, key)
		}
		return "", fmt.Errorf("failed to hget key %s field %s: %w", key, field, err)
	}
	return val, nil
}

// HDel 删除哈希字段
func (r *RedisClient) HDel(key string, fields ...string) error {
	ctx := context.Background()
	err := r.client.HDel(ctx, key, fields...).Err()
	if err != nil {
		return fmt.Errorf("failed to hdel fields from key %s: %w", key, err)
	}
	return nil
}

// HExists 检查哈希字段是否存在
func (r *RedisClient) HExists(key, field string) (bool, error) {
	ctx := context.Background()
	exists, err := r.client.HExists(ctx, key, field).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check hexists for key %s field %s: %w", key, field, err)
	}
	return exists, nil
}

// HGetAll 获取哈希表中所有字段和值
func (r *RedisClient) HGetAll(key string) (map[string]string, error) {
	ctx := context.Background()
	result, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to hgetall key %s: %w", key, err)
	}
	return result, nil
}

// HKeys 获取哈希表中所有字段
func (r *RedisClient) HKeys(key string) ([]string, error) {
	ctx := context.Background()
	keys, err := r.client.HKeys(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to hkeys key %s: %w", key, err)
	}
	return keys, nil
}

// HVals 获取哈希表中所有值
func (r *RedisClient) HVals(key string) ([]string, error) {
	ctx := context.Background()
	vals, err := r.client.HVals(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to hvals key %s: %w", key, err)
	}
	return vals, nil
}

// HLen 获取哈希表字段数量
func (r *RedisClient) HLen(key string) (int64, error) {
	ctx := context.Background()
	length, err := r.client.HLen(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to hlen key %s: %w", key, err)
	}
	return length, nil
}

// HMSet 批量设置哈希字段
func (r *RedisClient) HMSet(key string, values map[string]interface{}) error {
	ctx := context.Background()

	// 转换值为字符串
	stringValues := make(map[string]interface{}, len(values))
	for k, v := range values {
		switch val := v.(type) {
		case string:
			stringValues[k] = val
		case []byte:
			stringValues[k] = string(val)
		default:
			bytes, err := json.Marshal(v)
			if err != nil {
				return fmt.Errorf("failed to marshal value for field %s: %w", k, err)
			}
			stringValues[k] = string(bytes)
		}
	}

	err := r.client.HMSet(ctx, key, stringValues).Err()
	if err != nil {
		return fmt.Errorf("failed to hmset key %s: %w", key, err)
	}
	return nil
}

// HMGet 批量获取哈希字段
func (r *RedisClient) HMGet(key string, fields ...string) ([]interface{}, error) {
	ctx := context.Background()
	results, err := r.client.HMGet(ctx, key, fields...).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to hmget key %s: %w", key, err)
	}
	return results, nil
}

// ==================== List 操作 ====================

// LPush 从左侧推入元素
func (r *RedisClient) LPush(key string, values ...interface{}) error {
	ctx := context.Background()
	err := r.client.LPush(ctx, key, values...).Err()
	if err != nil {
		return fmt.Errorf("failed to lpush to key %s: %w", key, err)
	}
	return nil
}

// RPush 从右侧推入元素
func (r *RedisClient) RPush(key string, values ...interface{}) error {
	ctx := context.Background()
	err := r.client.RPush(ctx, key, values...).Err()
	if err != nil {
		return fmt.Errorf("failed to rpush to key %s: %w", key, err)
	}
	return nil
}

// LPop 从左侧弹出元素
func (r *RedisClient) LPop(key string) (string, error) {
	ctx := context.Background()
	val, err := r.client.LPop(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("list %s is empty", key)
		}
		return "", fmt.Errorf("failed to lpop from key %s: %w", key, err)
	}
	return val, nil
}

// RPop 从右侧弹出元素
func (r *RedisClient) RPop(key string) (string, error) {
	ctx := context.Background()
	val, err := r.client.RPop(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("list %s is empty", key)
		}
		return "", fmt.Errorf("failed to rpop from key %s: %w", key, err)
	}
	return val, nil
}

// LRange 获取列表指定范围的元素
func (r *RedisClient) LRange(key string, start, stop int64) ([]string, error) {
	ctx := context.Background()
	results, err := r.client.LRange(ctx, key, start, stop).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to lrange key %s: %w", key, err)
	}
	return results, nil
}

// LLen 获取列表长度
func (r *RedisClient) LLen(key string) (int64, error) {
	ctx := context.Background()
	length, err := r.client.LLen(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get length of list %s: %w", key, err)
	}
	return length, nil
}

// LRem 移除列表中与参数 VALUE 相等的元素
func (r *RedisClient) LRem(key string, count int64, value interface{}) (int64, error) {
	ctx := context.Background()
	removed, err := r.client.LRem(ctx, key, count, value).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to lrem from key %s: %w", key, err)
	}
	return removed, nil
}

// LTrim 对一个列表进行修剪(trim)
func (r *RedisClient) LTrim(key string, start, stop int64) error {
	ctx := context.Background()
	err := r.client.LTrim(ctx, key, start, stop).Err()
	if err != nil {
		return fmt.Errorf("failed to ltrim key %s: %w", key, err)
	}
	return nil
}

// ==================== Set 操作 ====================

// SAdd 向集合添加一个或多个成员
func (r *RedisClient) SAdd(key string, members ...interface{}) (int64, error) {
	ctx := context.Background()
	added, err := r.client.SAdd(ctx, key, members...).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to sadd to key %s: %w", key, err)
	}
	return added, nil
}

// SMembers 返回集合中的所有成员
func (r *RedisClient) SMembers(key string) ([]string, error) {
	ctx := context.Background()
	members, err := r.client.SMembers(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to smembers key %s: %w", key, err)
	}
	return members, nil
}

// SIsMember 判断 member 元素是否是集合 key 的成员
func (r *RedisClient) SIsMember(key string, member interface{}) (bool, error) {
	ctx := context.Background()
	isMember, err := r.client.SIsMember(ctx, key, member).Result()
	if err != nil {
		return false, fmt.Errorf("failed to sismember key %s: %w", key, err)
	}
	return isMember, nil
}

// SRem 移除集合中一个或多个成员
func (r *RedisClient) SRem(key string, members ...interface{}) (int64, error) {
	ctx := context.Background()
	removed, err := r.client.SRem(ctx, key, members...).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to srem from key %s: %w", key, err)
	}
	return removed, nil
}

// SCard 获取集合的成员数
func (r *RedisClient) SCard(key string) (int64, error) {
	ctx := context.Background()
	count, err := r.client.SCard(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to scard key %s: %w", key, err)
	}
	return count, nil
}

// SPop 移除并返回集合中的一个随机元素
func (r *RedisClient) SPop(key string) (string, error) {
	ctx := context.Background()
	member, err := r.client.SPop(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("set %s is empty", key)
		}
		return "", fmt.Errorf("failed to spop from key %s: %w", key, err)
	}
	return member, nil
}

// ==================== Sorted Set 操作 ====================

// ZAdd 向有序集合添加一个或多个成员
func (r *RedisClient) ZAdd(key string, members ...*redis.Z) (int64, error) {
	ctx := context.Background()
	added, err := r.client.ZAdd(ctx, key, members...).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to zadd to key %s: %w", key, err)
	}
	return added, nil
}

// ZRange 返回有序集中指定范围的成员
func (r *RedisClient) ZRange(key string, start, stop int64) ([]string, error) {
	ctx := context.Background()
	members, err := r.client.ZRange(ctx, key, start, stop).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to zrange key %s: %w", key, err)
	}
	return members, nil
}

// ZRevRange 返回有序集中指定范围的成员(分数从高到低)
func (r *RedisClient) ZRevRange(key string, start, stop int64) ([]string, error) {
	ctx := context.Background()
	members, err := r.client.ZRevRange(ctx, key, start, stop).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to zrevrange key %s: %w", key, err)
	}
	return members, nil
}

// ZRem 移除有序集合中的一个或多个成员
func (r *RedisClient) ZRem(key string, members ...interface{}) (int64, error) {
	ctx := context.Background()
	removed, err := r.client.ZRem(ctx, key, members...).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to zrem from key %s: %w", key, err)
	}
	return removed, nil
}

// ZCard 获取有序集合的成员数
func (r *RedisClient) ZCard(key string) (int64, error) {
	ctx := context.Background()
	count, err := r.client.ZCard(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to zcard key %s: %w", key, err)
	}
	return count, nil
}

// ZScore 返回有序集中指定成员的分数
func (r *RedisClient) ZScore(key, member string) (float64, error) {
	ctx := context.Background()
	score, err := r.client.ZScore(ctx, key, member).Result()
	if err != nil {
		if err == redis.Nil {
			return 0, fmt.Errorf("member %s does not exist in zset %s", member, key)
		}
		return 0, fmt.Errorf("failed to zscore key %s member %s: %w", key, member, err)
	}
	return score, nil
}

// ==================== 其他操作 ====================

// Close 关闭Redis连接
func (r *RedisClient) Close() error {
	if r.client != nil {
		return r.client.Close()
	}
	return nil
}
