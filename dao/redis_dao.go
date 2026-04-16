package dao

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

const msgQueueKey = "chatgo:msg_queue"

// RedisDAO Redis数据访问对象
type RedisDAO struct {
	rdb *redis.Client
}

// NewRedisDAO 构造函数
func NewRedisDAO(rdb *redis.Client) *RedisDAO {
	return &RedisDAO{rdb: rdb}
}

// PushMessage 将消息序列化后推入队列
func (d *RedisDAO) PushMessage(ctx context.Context, msg any) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return d.rdb.LPush(ctx, msgQueueKey, data).Err()
}

// PopMessage 阻塞等待并取出一条消息，返回原始JSON字节
func (d *RedisDAO) PopMessage(ctx context.Context) ([]byte, error) {
	result, err := d.rdb.BRPop(ctx, 0, msgQueueKey).Result()
	if err != nil {
		return nil, err
	}
	// result[0] 是 key，result[1] 是值
	return []byte(result[1]), nil
}
